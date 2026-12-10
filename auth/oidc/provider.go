// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidcauth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	oidctoken "github.com/DataDog/datadog-api-client-go/v2/auth/oidc/token"
)

// ProviderName is the DelegatedTokenConfig.Provider value for this package.
const ProviderName = "oidc"

const (
	proofPrefix     = "oidc-"
	maxResponseSize = 1 << 20
)

// Option configures a Provider.
type Option func(*Provider) error

// WithHTTPClient sets the client used for the Datadog delegated-token exchange; redirects are never followed.
func WithHTTPClient(client *http.Client) Option {
	return func(provider *Provider) error {
		if client == nil {
			return errors.New("HTTP client must not be nil")
		}
		provider.httpClient = withoutRedirects(client)
		return nil
	}
}

// withoutRedirects copies client so a redirect cannot forward the proof, which contains the workload token, to another URL.
func withoutRedirects(client *http.Client) *http.Client {
	copied := *client
	copied.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &copied
}

// Provider implements datadog.DelegatedTokenProvider for custom OIDC workload identity tokens.
type Provider struct {
	tokenFile  string
	tokenEnv   string
	httpClient *http.Client
	now        func() time.Time
}

var _ datadog.DelegatedTokenProvider = (*Provider)(nil)

// New creates a custom OIDC delegated-token provider; exactly one token source is required.
func New(options ...Option) (*Provider, error) {
	provider := &Provider{httpClient: withoutRedirects(&http.Client{Timeout: 30 * time.Second}), now: time.Now}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option(provider); err != nil {
			return nil, err
		}
	}
	if (provider.tokenFile == "") == (provider.tokenEnv == "") {
		return nil, errors.New("exactly one of WithTokenFile or WithTokenEnv is required")
	}
	return provider, nil
}

// Authenticate exchanges a Datadog-scoped workload token for a Datadog delegated token.
func (provider *Provider) Authenticate(ctx context.Context, config *datadog.DelegatedTokenConfig) (*datadog.DelegatedTokenCredentials, error) {
	if config == nil {
		return nil, errors.New("missing delegated token configuration")
	}
	proof, err := provider.Proof(config.OrgUUID)
	if err != nil {
		return nil, err
	}

	tokenURL, err := datadog.GetDelegatedTokenUrl(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolving Datadog delegated token URL: %w", err)
	}
	credentials, err := provider.exchangeDelegatedToken(ctx, tokenURL, config.OrgUUID, proof)
	if err != nil {
		return nil, fmt.Errorf("exchanging workload token for Datadog delegated token: %w", err)
	}
	return credentials, nil
}

// Proof reads the workload token, refuses it unless it is Datadog-scoped, and returns the Delegated proof.
func (provider *Provider) Proof(orgUUID string) (string, error) {
	if orgUUID == "" {
		return "", errors.New("missing org UUID in delegated token configuration")
	}
	token, err := provider.readToken()
	if err != nil {
		return "", err
	}
	// The token must never reach Datadog unless it is addressed only to Datadog.
	if err := oidctoken.CheckDatadogScoped(token, orgUUID, provider.now()); err != nil {
		return "", err
	}
	return proofPrefix + token, nil
}

// readToken obtains the workload token from the configured source and refuses malformed values.
func (provider *Provider) readToken() (string, error) {
	raw, err := provider.rawToken()
	if err != nil {
		return "", err
	}
	return oidctoken.Normalize(raw)
}

// Deprecated: use oidctoken.TokenScopeError.
type TokenScopeError = oidctoken.TokenScopeError

// Deprecated: use oidctoken.CheckDatadogScoped.
func CheckDatadogScoped(token, orgUUID string, now time.Time) error {
	return oidctoken.CheckDatadogScoped(token, orgUUID, now)
}

func (provider *Provider) exchangeDelegatedToken(ctx context.Context, tokenURL, orgUUID, proof string) (*datadog.DelegatedTokenCredentials, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("creating Datadog delegated token request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Delegated "+proof)

	response, err := provider.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("requesting Datadog delegated token: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading Datadog delegated token response: %w", err)
	}
	if len(body) > maxResponseSize {
		return nil, errors.New("Datadog delegated token response exceeds 1 MiB")
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Datadog delegated token endpoint returned %s", response.Status)
	}

	credentials, err := datadog.ParseDelegatedTokenResponse(body, orgUUID, proof)
	if err != nil {
		// The core parser may echo the response body, which can contain token material.
		return nil, errors.New("parsing Datadog delegated token response: invalid response")
	}
	if credentials.DelegatedToken == "" {
		return nil, errors.New("Datadog delegated token endpoint returned an empty token")
	}
	return credentials, nil
}
