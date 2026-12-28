// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidctoken

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	azureIMDSURL             = "http://169.254.169.254/metadata/identity/oauth2/token"
	defaultAzureAuthorityURL = "https://login.microsoftonline.com"
)

// WithAzureManagedIdentity requests a Microsoft Entra access token for app from the instance metadata service
// on every exchange. Entra cannot issue a datadog/{orgUUID} audience, so app is the customer's Datadog Entra
// application (its client ID or App ID URI) and the org is named by a signed dd_org_uuid claim from a
// claims-mapping policy on it. clientID selects a user-assigned managed identity; empty selects the
// system-assigned identity. The token identifies the managed identity.
func WithAzureManagedIdentity(app, clientID string) Option {
	return func(provider *Provider) error {
		if app == "" {
			return errors.New("Azure Datadog application must not be empty")
		}
		return provider.setSource(func(ctx context.Context, provider *Provider, _ string) (string, error) {
			query := url.Values{"api-version": {"2018-02-01"}, "resource": {app}}
			if clientID != "" {
				query.Set("client_id", clientID)
			}
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, azureIMDSURL+"?"+query.Encode(), http.NoBody)
			if err != nil {
				return "", fmt.Errorf("creating Azure managed identity request: %w", err)
			}
			request.Header.Set("Metadata", "true")
			return provider.fetchAzureToken(request, "Azure instance metadata service")
		})
	}
}

// WithAzureClientSecret requests a Microsoft Entra access token for app on every exchange with the OAuth 2.0
// client credentials grant, authenticating as clientID in tenantID with secret. See WithAzureManagedIdentity
// for how app and the org claim are configured. The token identifies the client application.
func WithAzureClientSecret(app, tenantID, clientID, secret string) Option {
	return func(provider *Provider) error {
		if secret == "" {
			return errors.New("Azure client secret must not be empty")
		}
		return provider.setAzureClientCredentials(app, tenantID, clientID, func(context.Context) (url.Values, error) {
			return url.Values{"client_secret": {secret}}, nil
		})
	}
}

// WithAzureClientAssertion requests a Microsoft Entra access token for app on every exchange with the OAuth 2.0
// client credentials grant, authenticating as clientID in tenantID with a federated client assertion
// (RFC 7523). assertion returns a JWT whose issuer, subject and audience match a federated identity credential
// on the client application, such as the AKS workload identity token; see AssertionFromFile. See
// WithAzureManagedIdentity for how app and the org claim are configured. The token identifies the client
// application.
func WithAzureClientAssertion(app, tenantID, clientID string, assertion func(context.Context) (string, error)) Option {
	return func(provider *Provider) error {
		if assertion == nil {
			return errors.New("Azure client assertion function must not be nil")
		}
		return provider.setAzureClientCredentials(app, tenantID, clientID, func(ctx context.Context) (url.Values, error) {
			value, err := assertion(ctx)
			if err != nil {
				return nil, fmt.Errorf("getting Azure client assertion: %w", err)
			}
			value = strings.TrimSpace(value)
			if value == "" {
				return nil, errors.New("Azure client assertion is empty")
			}
			return url.Values{
				"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
				"client_assertion":      {value},
			}, nil
		})
	}
}

// AssertionFromFile returns an assertion function for WithAzureClientAssertion that reads path on every call,
// so a rotating file such as AZURE_FEDERATED_TOKEN_FILE is picked up.
func AssertionFromFile(path string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) {
		content, err := ReadFile(path)
		return string(content), err
	}
}

func (provider *Provider) setAzureClientCredentials(app, tenantID, clientID string, credential func(context.Context) (url.Values, error)) error {
	switch {
	case app == "":
		return errors.New("Azure Datadog application must not be empty")
	case tenantID == "":
		return errors.New("Azure tenant ID must not be empty")
	case clientID == "":
		return errors.New("Azure client ID must not be empty")
	}
	return provider.setSource(func(ctx context.Context, provider *Provider, _ string) (string, error) {
		form, err := credential(ctx)
		if err != nil {
			return "", err
		}
		form.Set("grant_type", "client_credentials")
		form.Set("client_id", clientID)
		form.Set("scope", strings.TrimRight(app, "/")+"/.default")
		authority := os.Getenv("AZURE_AUTHORITY_HOST")
		if authority == "" {
			authority = defaultAzureAuthorityURL
		}
		endpoint := strings.TrimRight(authority, "/") + "/" + url.PathEscape(tenantID) + "/oauth2/v2.0/token"
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
		if err != nil {
			return "", fmt.Errorf("creating Microsoft Entra token request: %w", err)
		}
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return provider.fetchAzureToken(request, "Microsoft Entra token endpoint")
	})
}

func (provider *Provider) fetchAzureToken(request *http.Request, endpoint string) (string, error) {
	body, err := provider.fetch(request, endpoint, entraErrorCode)
	if err != nil {
		return "", err
	}
	var response struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("parsing %s response: invalid response", endpoint)
	}
	return response.AccessToken, nil
}

// entraErrorCode returns the OAuth error and its AADSTS code, such as "invalid_client AADSTS700213".
func entraErrorCode(body []byte) string {
	var response struct {
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if json.Unmarshal(body, &response) != nil || response.Error == "" {
		return ""
	}
	if code, _, ok := strings.Cut(response.Description, ":"); ok && strings.HasPrefix(code, "AADSTS") {
		return response.Error + " " + code
	}
	return response.Error
}
