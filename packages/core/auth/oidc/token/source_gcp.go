// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidctoken

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

const (
	defaultGCPMetadataHost = "metadata.google.internal"
	gcpIAMCredentialsURL   = "https://iamcredentials.googleapis.com"
)

// WithGCPMetadata requests a Google-signed ID token for the Datadog audience from the GCP metadata server
// on every exchange, for workloads on Compute Engine, GKE, Cloud Run and similar runtimes.
// serviceAccount selects an attached service account by email; empty selects the default account.
// GCE_METADATA_HOST overrides the metadata server host.
func WithGCPMetadata(serviceAccount string) Option {
	return func(provider *Provider) error {
		account := serviceAccount
		if account == "" {
			account = "default"
		}
		return provider.setSource(func(ctx context.Context, provider *Provider, audience string) (string, error) {
			host := os.Getenv("GCE_METADATA_HOST")
			if host == "" {
				host = defaultGCPMetadataHost
			}
			query := url.Values{"audience": {audience}, "format": {"full"}}
			endpoint := "http://" + host + "/computeMetadata/v1/instance/service-accounts/" + url.PathEscape(account) + "/identity?" + query.Encode()
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
			if err != nil {
				return "", fmt.Errorf("creating GCP metadata request: %w", err)
			}
			request.Header.Set("Metadata-Flavor", "Google")
			body, err := provider.fetch(request, "GCP metadata server", googleErrorCode)
			return string(body), err
		})
	}
}

// WithGCPImpersonation mints a Google-signed ID token for the Datadog audience on every exchange by calling
// IAM Credentials generateIdToken for serviceAccount. accessToken returns an OAuth 2.0 access token for a
// caller granted roles/iam.serviceAccountOpenIdTokenCreator on serviceAccount, for example from an
// oauth2.TokenSource built by golang.org/x/oauth2/google.
func WithGCPImpersonation(serviceAccount string, accessToken func(context.Context) (string, error)) Option {
	return func(provider *Provider) error {
		if serviceAccount == "" {
			return errors.New("GCP service account must not be empty")
		}
		if accessToken == nil {
			return errors.New("GCP access token function must not be nil")
		}
		return provider.setSource(func(ctx context.Context, provider *Provider, audience string) (string, error) {
			access, err := accessToken(ctx)
			if err != nil {
				return "", fmt.Errorf("getting GCP access token: %w", err)
			}
			payload, err := json.Marshal(map[string]any{"audience": audience, "includeEmail": true})
			if err != nil {
				return "", fmt.Errorf("encoding generateIdToken request: %w", err)
			}
			endpoint := gcpIAMCredentialsURL + "/v1/projects/-/serviceAccounts/" + url.PathEscape(serviceAccount) + ":generateIdToken"
			request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
			if err != nil {
				return "", fmt.Errorf("creating generateIdToken request: %w", err)
			}
			request.Header.Set("Authorization", "Bearer "+access)
			request.Header.Set("Content-Type", "application/json")
			body, err := provider.fetch(request, "GCP generateIdToken", googleErrorCode)
			if err != nil {
				return "", err
			}
			var response struct {
				Token string `json:"token"`
			}
			if err := json.Unmarshal(body, &response); err != nil {
				return "", errors.New("parsing GCP generateIdToken response: invalid response")
			}
			return response.Token, nil
		})
	}
}

// googleErrorCode returns a Google API error status such as PERMISSION_DENIED.
func googleErrorCode(body []byte) string {
	var response struct {
		Error struct {
			Status string `json:"status"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &response) != nil {
		return ""
	}
	return response.Error.Status
}
