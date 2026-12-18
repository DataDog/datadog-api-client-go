// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package credhelperauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ProviderName is the DelegatedTokenConfig.Provider value for this package.
const ProviderName = "credential-helper"

const (
	helperTimeout = 60 * time.Second
	maxStderr     = 1024
)

// Option configures a Provider.
type Option func(*Provider) error

// WithSite sets the Datadog site, such as datadoghq.eu.
func WithSite(site string) Option {
	return func(provider *Provider) error {
		provider.selector.Site = site
		return nil
	}
}

// WithOrg selects the org by numeric org ID or by an alias from the config.
func WithOrg(org string) Option {
	return func(provider *Provider) error {
		provider.selector.Org = org
		return nil
	}
}

// WithOrgUUID selects the org by UUID.
func WithOrgUUID(orgUUID string) Option {
	return func(provider *Provider) error {
		provider.selector.OrgUUID = orgUUID
		return nil
	}
}

// WithConfigFile reads the config from path instead of the default locations; the file must exist.
func WithConfigFile(path string) Option {
	return func(provider *Provider) error {
		provider.configPath = path
		return nil
	}
}

// Provider implements datadog.DelegatedTokenProvider by running a credential helper.
type Provider struct {
	selector   Selector
	configPath string

	target  Target
	helper  string
	options map[string]string
}

var _ datadog.DelegatedTokenProvider = (*Provider)(nil)

// New resolves the org and helper from options, the environment and the config; it returns an error wrapping
// ErrNotConfigured when no helper is configured.
func New(options ...Option) (*Provider, error) {
	provider := &Provider{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option(provider); err != nil {
			return nil, err
		}
	}
	path, required := provider.configPath, provider.configPath != ""
	if path == "" {
		path, required = ConfigPath(), os.Getenv(EnvConfig) != ""
	}
	config, err := LoadConfig(path, required)
	if err != nil {
		return nil, err
	}
	if !config.configured(os.Getenv) {
		return nil, ErrNotConfigured
	}
	resolved, err := config.resolve(provider.selector, os.Getenv)
	if err != nil {
		return nil, err
	}
	provider.target, provider.helper, provider.options = resolved.target, resolved.helper, resolved.options
	return provider, nil
}

// Target returns the site and org the provider requests credentials for.
func (provider *Provider) Target() Target {
	return provider.target
}

// DelegatedTokenConfig returns a configuration for datadog.Configuration.DelegatedTokenConfig.
func (provider *Provider) DelegatedTokenConfig() *datadog.DelegatedTokenConfig {
	return &datadog.DelegatedTokenConfig{OrgUUID: provider.target.OrgUUID, Provider: ProviderName, ProviderAuth: provider}
}

// Authenticate runs the helper and returns its token with its real expiration; the client applies the refresh margin.
func (provider *Provider) Authenticate(ctx context.Context, config *datadog.DelegatedTokenConfig) (*datadog.DelegatedTokenCredentials, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if config != nil && config.OrgUUID != "" && !strings.EqualFold(config.OrgUUID, provider.target.OrgUUID) {
		return nil, errors.New("the delegated token configuration names a different org than the credential helper")
	}
	if err := provider.checkDestination(ctx); err != nil {
		return nil, err
	}
	status, err := provider.Credential(ctx)
	if err != nil {
		return nil, err
	}
	// A credential without an expiration is fetched again for every request.
	expiration := time.Now()
	if status.ExpirationTimestamp != nil {
		expiration = *status.ExpirationTimestamp
	}
	return &datadog.DelegatedTokenCredentials{
		OrgUUID:        provider.target.OrgUUID,
		DelegatedToken: status.Token,
		Expiration:     expiration,
	}, nil
}

// checkDestination refuses to mint a token the client would send anywhere but the target site over https.
func (provider *Provider) checkDestination(ctx context.Context) error {
	serverURL, err := datadog.GetDelegatedTokenUrl(ctx)
	if err != nil {
		return fmt.Errorf("resolving the Datadog server URL: %w", err)
	}
	parsed, err := url.Parse(serverURL)
	if err != nil {
		return errors.New("resolving the Datadog server URL: invalid URL")
	}
	host, site := strings.ToLower(parsed.Hostname()), provider.target.Site
	if parsed.Scheme != "https" || siteOfHost(host) != site {
		return fmt.Errorf("refusing to get a credential for %s: the client is configured to send it to %s://%s", site, parsed.Scheme, host)
	}
	return nil
}

// Credential runs the helper's get verb and returns the checked credential.
func (provider *Provider) Credential(ctx context.Context) (CredentialStatus, error) {
	request := newRequest(provider.target, provider.options)
	var stdout limitedBuffer
	stdout.limit = maxCredentialSize + 1
	if err := provider.run(ctx, "get", request, &stdout); err != nil {
		return CredentialStatus{}, err
	}
	status, err := decodeCredential(&stdout.buffer, request, time.Now())
	if err != nil {
		return CredentialStatus{}, fmt.Errorf("%s: %w", provider.binary(), err)
	}
	return status, nil
}

// Erase runs the helper's erase verb so it drops any credential it cached for the target.
func (provider *Provider) Erase(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return provider.run(ctx, "erase", newRequest(provider.target, provider.options), &limitedBuffer{})
}

func (provider *Provider) binary() string {
	return HelperPrefix + provider.helper
}

func (provider *Provider) run(ctx context.Context, verb string, request Request, stdout *limitedBuffer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	input, err := json.Marshal(request)
	if err != nil {
		return err
	}
	runCtx, cancel := context.WithTimeout(ctx, helperTimeout)
	defer cancel()
	stderr := limitedBuffer{limit: maxStderr}
	command := exec.CommandContext(runCtx, provider.binary(), verb)
	command.Stdin = bytes.NewReader(input)
	command.Stdout = stdout
	command.Stderr = &stderr
	command.WaitDelay = 5 * time.Second
	err = command.Run()
	switch {
	case err == nil:
		return nil
	case errors.Is(err, exec.ErrNotFound):
		return fmt.Errorf("credential helper %s not found on PATH", provider.binary())
	case runCtx.Err() != nil:
		return fmt.Errorf("credential helper %s %s did not finish: %w", provider.binary(), verb, runCtx.Err())
	}
	reason := strings.TrimSpace(stderr.buffer.String())
	if stderr.truncated {
		reason += "..."
	}
	if reason == "" {
		return fmt.Errorf("credential helper %s %s: %w", provider.binary(), verb, err)
	}
	return fmt.Errorf("credential helper %s %s: %w: %s", provider.binary(), verb, err, reason)
}

// limitedBuffer keeps the first limit bytes and drops the rest, so a noisy helper can't exhaust memory.
type limitedBuffer struct {
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (writer *limitedBuffer) Write(data []byte) (int, error) {
	if room := writer.limit - writer.buffer.Len(); room < len(data) {
		writer.truncated = true
		if room > 0 {
			writer.buffer.Write(data[:room])
		}
		return len(data), nil
	}
	writer.buffer.Write(data)
	return len(data), nil
}
