// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidcauth

import (
	"context"

	oidctoken "github.com/DataDog/datadog-api-client-go/v2/auth/oidc/token"
)

// WithAzureManagedIdentity requests a Microsoft Entra access token for app from the instance metadata service
// on every exchange. Entra cannot issue a datadog/{orgUUID} audience, so app is the customer's Datadog Entra
// application (its client ID or App ID URI) and the org is named by a signed dd_org_uuid claim from a
// claims-mapping policy on it. clientID selects a user-assigned managed identity; empty selects the
// system-assigned identity. The token identifies the managed identity.
func WithAzureManagedIdentity(app, clientID string) Option {
	return withTokenOption(oidctoken.WithAzureManagedIdentity(app, clientID))
}

// WithAzureClientSecret requests a Microsoft Entra access token for app on every exchange with the OAuth 2.0
// client credentials grant, authenticating as clientID in tenantID with secret. See WithAzureManagedIdentity
// for how app and the org claim are configured. The token identifies the client application.
func WithAzureClientSecret(app, tenantID, clientID, secret string) Option {
	return withTokenOption(oidctoken.WithAzureClientSecret(app, tenantID, clientID, secret))
}

// WithAzureClientAssertion requests a Microsoft Entra access token for app on every exchange with the OAuth 2.0
// client credentials grant, authenticating as clientID in tenantID with a federated client assertion
// (RFC 7523). assertion returns a JWT whose issuer, subject and audience match a federated identity credential
// on the client application, such as the AKS workload identity token; see AssertionFromFile. See
// WithAzureManagedIdentity for how app and the org claim are configured. The token identifies the client
// application.
func WithAzureClientAssertion(app, tenantID, clientID string, assertion func(context.Context) (string, error)) Option {
	return withTokenOption(oidctoken.WithAzureClientAssertion(app, tenantID, clientID, assertion))
}

// AssertionFromFile returns an assertion function for WithAzureClientAssertion that reads path on every call,
// so a rotating file such as AZURE_FEDERATED_TOKEN_FILE is picked up.
func AssertionFromFile(path string) func(context.Context) (string, error) {
	return oidctoken.AssertionFromFile(path)
}
