// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidcauth

import (
	"context"

	oidctoken "github.com/DataDog/datadog-api-client-go/packages/core/auth/oidc/token"
)

// WithGCPMetadata requests a Google-signed ID token for the Datadog audience from the GCP metadata server
// on every exchange, for workloads on Compute Engine, GKE, Cloud Run and similar runtimes.
// serviceAccount selects an attached service account by email; empty selects the default account.
// GCE_METADATA_HOST overrides the metadata server host.
func WithGCPMetadata(serviceAccount string) Option {
	return withTokenOption(oidctoken.WithGCPMetadata(serviceAccount))
}

// WithGCPImpersonation mints a Google-signed ID token for the Datadog audience on every exchange by calling
// IAM Credentials generateIdToken for serviceAccount. accessToken returns an OAuth 2.0 access token for a
// caller granted roles/iam.serviceAccountOpenIdTokenCreator on serviceAccount, for example from an
// oauth2.TokenSource built by golang.org/x/oauth2/google.
func WithGCPImpersonation(serviceAccount string, accessToken func(context.Context) (string, error)) Option {
	return withTokenOption(oidctoken.WithGCPImpersonation(serviceAccount, accessToken))
}
