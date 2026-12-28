// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidctoken

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	proofPrefix     = "oidc-"
	maxResponseSize = 1 << 20
)

// Option configures a Provider.
type Option func(*Provider) error

// WithHTTPClient sets the client used to obtain workload tokens; redirects are never followed.
func WithHTTPClient(client *http.Client) Option {
	return func(provider *Provider) error {
		if client == nil {
			return errors.New("HTTP client must not be nil")
		}
		provider.httpClient = withoutRedirects(client)
		return nil
	}
}

// withoutRedirects copies client so a redirect cannot forward workload credentials to another URL.
func withoutRedirects(client *http.Client) *http.Client {
	copied := *client
	copied.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &copied
}

var defaultTransport = newDefaultTransport()

func newDefaultTransport() http.RoundTripper {
	if transport, ok := http.DefaultTransport.(*http.Transport); ok {
		cloned := transport.Clone()
		cloned.Proxy = defaultProxy
		return cloned
	}
	return http.DefaultTransport
}

// defaultProxy honors environment proxy settings for external identity providers while bypassing
// HTTP_PROXY for local cloud metadata endpoints (GCP metadata server and Azure IMDS). Callers that
// need to route metadata requests through a proxy can pass an explicit client via WithHTTPClient.
func defaultProxy(request *http.Request) (*url.URL, error) {
	host := request.URL.Hostname()
	if host == "169.254.169.254" || strings.EqualFold(host, "metadata.google.internal") || strings.EqualFold(host, "metadata.goog") {
		return nil, nil
	}
	return http.ProxyFromEnvironment(request)
}

func defaultHTTPClient() *http.Client {
	return withoutRedirects(&http.Client{
		Timeout:   30 * time.Second,
		Transport: defaultTransport,
	})
}

// Provider acquires custom OIDC workload tokens, enforces Datadog scoping, and formats Delegated proofs.
// It imports only the standard library so intake clients such as the Datadog Agent can share token sources
// without linking api/datadog.
type Provider struct {
	source     tokenSource
	sources    int
	httpClient *http.Client
	now        func() time.Time
}

// New creates a custom OIDC proof provider; exactly one token source option is required.
func New(options ...Option) (*Provider, error) {
	provider := &Provider{httpClient: defaultHTTPClient(), now: time.Now}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option(provider); err != nil {
			return nil, err
		}
	}
	if provider.sources != 1 {
		return nil, errors.New("exactly one token source option is required: WithTokenFile, WithTokenEnv, WithGCPMetadata, WithGCPImpersonation, WithAzureManagedIdentity, WithAzureClientSecret or WithAzureClientAssertion")
	}
	return provider, nil
}

// Proof is ProofContext with a background context.
func (provider *Provider) Proof(orgUUID string) (string, error) {
	return provider.ProofContext(context.Background(), orgUUID)
}

// ProofContext obtains the workload token, refuses it unless it is scoped to orgUUID, and returns the Delegated proof.
func (provider *Provider) ProofContext(ctx context.Context, orgUUID string) (string, error) {
	if ctx == nil {
		return "", errors.New("missing context")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if orgUUID == "" {
		return "", errors.New("missing org UUID in delegated token configuration")
	}
	token, err := provider.readToken(ctx, audiencePrefix+orgUUID)
	if err != nil {
		return "", err
	}
	// The token must never reach Datadog unless it names the configured org and has no other audience.
	if err := CheckDatadogScoped(token, orgUUID, provider.now()); err != nil {
		return "", err
	}
	return proofPrefix + token, nil
}

// readToken obtains the workload token from the configured source and refuses malformed values.
func (provider *Provider) readToken(ctx context.Context, audience string) (string, error) {
	raw, err := provider.source(ctx, provider, audience)
	if err != nil {
		return "", err
	}
	return Normalize(raw)
}

// tokenSource returns a workload token. audience is the Datadog audience for the configured org; sources
// whose identity provider cannot issue it request their own resource instead. Each token source option
// lives in its own source_*.go file and registers one tokenSource with setSource.
type tokenSource func(ctx context.Context, provider *Provider, audience string) (string, error)

func (provider *Provider) setSource(source tokenSource) error {
	provider.source = source
	provider.sources++
	return nil
}

// fetch sends a token request with the provider's HTTP client and returns the bounded response body.
// Failures name the endpoint, the HTTP status and the identity provider's error code, never the body,
// which can echo credentials or identifiers.
func (provider *Provider) fetch(request *http.Request, endpoint string, errorCode func([]byte) string) ([]byte, error) {
	response, err := provider.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", endpoint, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading %s response: %w", endpoint, err)
	}
	if len(body) > maxResponseSize {
		return nil, fmt.Errorf("%s response exceeds 1 MiB", endpoint)
	}
	if response.StatusCode != http.StatusOK {
		if code := errorCode(body); code != "" {
			return nil, fmt.Errorf("%s returned %s (%s)", endpoint, response.Status, code)
		}
		return nil, fmt.Errorf("%s returned %s", endpoint, response.Status)
	}
	return body, nil
}
