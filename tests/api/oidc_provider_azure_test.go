package api

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	oidcauth "github.com/DataDog/datadog-api-client-go/v2/auth/oidc"
	oidctoken "github.com/DataDog/datadog-api-client-go/v2/auth/oidc/token"
)

const (
	testAzureApp    = "api://11111111-2222-3333-4444-555555555555"
	testAzureTenant = "22222222-3333-4444-5555-666666666666"
	testAzureClient = "33333333-4444-5555-6666-777777777777"
)

// oidcEntraToken is an Entra v2 access token for the Datadog application: its aud is the app's client ID.
func oidcEntraToken(t *testing.T, claims map[string]any) string {
	t.Helper()
	base := map[string]any{"aud": "11111111-2222-3333-4444-555555555555", "exp": time.Now().Add(time.Hour).Unix()}
	maps.Copy(base, claims)
	return oidcTestToken(t, base)
}

func TestOIDCAzureManagedIdentityRequestsDatadogApp(t *testing.T) {
	token := oidcEntraToken(t, map[string]any{"dd_org_uuid": testOrgUUID})
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusOK, oidcJSON(t, map[string]any{"access_token": token, "expires_on": "1999999999"})
	})

	proof, err := newOIDCSourceProvider(t, client, oidcauth.WithAzureManagedIdentity(testAzureApp, testAzureClient)).Proof(testOrgUUID)
	if err != nil {
		t.Fatalf("building proof: %v", err)
	}
	if proof != "oidc-"+token {
		t.Fatalf("proof = %q, want oidc-<token>", proof)
	}
	request := (*seen)[0]
	if request.host != "169.254.169.254" || request.path != "/metadata/identity/oauth2/token" {
		t.Errorf("request went to %s%s, want IMDS", request.host, request.path)
	}
	if request.query.Get("resource") != testAzureApp || request.query.Get("client_id") != testAzureClient || request.header.Get("Metadata") != "true" {
		t.Errorf("query = %v, want the Datadog app as the resource for the selected identity", request.query)
	}
}

func TestOIDCTokenAzureManagedIdentityStandalone(t *testing.T) {
	token := oidcEntraToken(t, map[string]any{"dd_org_uuid": testOrgUUID})
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusOK, oidcJSON(t, map[string]any{"access_token": token, "expires_on": "1999999999"})
	})

	provider, err := oidctoken.New(oidctoken.WithHTTPClient(client), oidctoken.WithAzureManagedIdentity(testAzureApp, testAzureClient))
	if err != nil {
		t.Fatalf("creating oidctoken provider: %v", err)
	}
	proof, err := provider.ProofContext(context.Background(), testOrgUUID)
	if err != nil {
		t.Fatalf("building proof: %v", err)
	}
	if proof != "oidc-"+token {
		t.Fatalf("proof = %q, want oidc-<token>", proof)
	}
	if request := (*seen)[0]; request.host != "169.254.169.254" || request.header.Get("Metadata") != "true" {
		t.Errorf("unexpected IMDS request: host=%s metadata=%q", request.host, request.header.Get("Metadata"))
	}
}

func TestOIDCAzureClientCredentials(t *testing.T) {
	assertionFile := filepath.Join(t.TempDir(), "assertion")
	oidcWriteToken(t, assertionFile, "platform-assertion")
	tests := []struct {
		name   string
		source oidcauth.Option
		want   map[string]string
		absent string
	}{
		{
			name:   "client secret",
			source: oidcauth.WithAzureClientSecret(testAzureApp, testAzureTenant, testAzureClient, "client-secret"),
			want:   map[string]string{"client_secret": "client-secret"},
			absent: "client_assertion",
		},
		{
			name:   "client assertion from file",
			source: oidcauth.WithAzureClientAssertion(testAzureApp, testAzureTenant, testAzureClient, oidcauth.AssertionFromFile(assertionFile)),
			want: map[string]string{
				"client_assertion":      "platform-assertion",
				"client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
			},
			absent: "client_secret",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("AZURE_AUTHORITY_HOST", "")
			token := oidcEntraToken(t, map[string]any{"dd_org_uuid": testOrgUUID})
			client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
				return http.StatusOK, oidcJSON(t, map[string]any{"access_token": token, "expires_in": 3599})
			})
			if _, err := newOIDCSourceProvider(t, client, test.source).Proof(testOrgUUID); err != nil {
				t.Fatalf("building proof: %v", err)
			}
			request := (*seen)[0]
			if request.host != "login.microsoftonline.com" || request.path != "/"+testAzureTenant+"/oauth2/v2.0/token" {
				t.Errorf("request went to %s%s, want the tenant's v2 token endpoint", request.host, request.path)
			}
			form, err := url.ParseQuery(request.body)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"grant_type": "client_credentials", "client_id": testAzureClient, "scope": testAzureApp + "/.default"}
			maps.Copy(want, test.want)
			for key, value := range want {
				if form.Get(key) != value {
					t.Errorf("form %s = %q, want %q", key, form.Get(key), value)
				}
			}
			if form.Has(test.absent) {
				t.Errorf("form unexpectedly has %s", test.absent)
			}
		})
	}
}

func TestOIDCAzureHonorsAuthorityHost(t *testing.T) {
	t.Setenv("AZURE_AUTHORITY_HOST", "https://login.sovereign.example/")
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusOK, oidcJSON(t, map[string]any{"access_token": oidcEntraToken(t, map[string]any{"dd_org_uuid": testOrgUUID})})
	})
	if _, err := newOIDCSourceProvider(t, client, oidcauth.WithAzureClientSecret(testAzureApp, testAzureTenant, testAzureClient, "s")).Proof(testOrgUUID); err != nil {
		t.Fatalf("building proof: %v", err)
	}
	if host := (*seen)[0].host; host != "login.sovereign.example" {
		t.Errorf("request went to %s, want AZURE_AUTHORITY_HOST", host)
	}
}

func TestOIDCAzureReportsOnlyTheEntraErrorCode(t *testing.T) {
	client, _ := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusBadRequest, oidcJSON(t, map[string]string{
			"error":             "invalid_client",
			"error_description": "AADSTS700213: No matching federated identity record found for presented assertion subject 'system:serviceaccount:ns:sa'. Trace ID: abc",
		})
	})
	assertion := func(context.Context) (string, error) { return "platform-assertion", nil }

	_, err := newOIDCSourceProvider(t, client, oidcauth.WithAzureClientAssertion(testAzureApp, testAzureTenant, testAzureClient, assertion)).Proof(testOrgUUID)
	if err == nil || !strings.Contains(err.Error(), "invalid_client AADSTS700213") {
		t.Fatalf("error = %v, want the OAuth error and AADSTS code", err)
	}
	for _, leaked := range []string{"system:serviceaccount", "Trace ID", "platform-assertion"} {
		if strings.Contains(err.Error(), leaked) {
			t.Errorf("error %q leaks %q", err, leaked)
		}
	}
}

func TestOIDCAzureRefusesTokenWithoutOrgClaim(t *testing.T) {
	client, _ := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusOK, oidcJSON(t, map[string]any{"access_token": oidcEntraToken(t, nil)})
	})

	_, err := newOIDCSourceProvider(t, client, oidcauth.WithAzureManagedIdentity(testAzureApp, "")).Proof(testOrgUUID)
	var scopeError *oidctoken.TokenScopeError
	if !errors.As(err, &scopeError) || !strings.Contains(scopeError.Reason, "no dd_org_uuid claim") {
		t.Fatalf("error = %v, want TokenScopeError about the missing dd_org_uuid claim", err)
	}
}

func TestCheckDatadogScopedAcceptsOrgClaimWithOtherAudience(t *testing.T) {
	future := time.Now().Add(time.Minute).Unix()
	tests := []struct {
		name   string
		claims map[string]any
		reason string
	}{
		{"matching claim", map[string]any{"aud": "app-client-id", "dd_org_uuid": testOrgUUID, "exp": future}, ""},
		{"matching claim without hyphens", map[string]any{"aud": "app-client-id", "dd_org_uuid": strings.ReplaceAll(testOrgUUID, "-", ""), "exp": future}, ""},
		{"mismatched claim", map[string]any{"aud": "app-client-id", "dd_org_uuid": "other-org", "exp": future}, "dd_org_uuid does not match"},
		{"claim with several audiences", map[string]any{"aud": []string{"app-client-id", "other-api"}, "dd_org_uuid": testOrgUUID, "exp": future}, "aud has 2 values"},
		{"claim with another org's audience", map[string]any{"aud": "datadog/other-org", "dd_org_uuid": testOrgUUID, "exp": future}, "datadog/ audience that does not match"},
		{"claim without expiry", map[string]any{"aud": "app-client-id", "dd_org_uuid": testOrgUUID}, "no exp claim"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := oidctoken.CheckDatadogScoped(oidcTestToken(t, test.claims), testOrgUUID, time.Now())
			if test.reason == "" {
				if err != nil {
					t.Fatalf("CheckDatadogScoped = %v, want success", err)
				}
				return
			}
			var scopeError *oidctoken.TokenScopeError
			if !errors.As(err, &scopeError) || !strings.Contains(scopeError.Reason, test.reason) {
				t.Fatalf("error = %v, want TokenScopeError containing %q", err, test.reason)
			}
		})
	}
}

func TestOIDCNewValidatesAzureOptions(t *testing.T) {
	assertion := func(context.Context) (string, error) { return "", nil }
	invalid := map[string][]oidcauth.Option{
		"managed identity no app":    {oidcauth.WithAzureManagedIdentity("", "")},
		"secret without secret":      {oidcauth.WithAzureClientSecret(testAzureApp, testAzureTenant, testAzureClient, "")},
		"secret without tenant":      {oidcauth.WithAzureClientSecret(testAzureApp, "", testAzureClient, "s")},
		"assertion without client":   {oidcauth.WithAzureClientAssertion(testAzureApp, testAzureTenant, "", assertion)},
		"assertion without function": {oidcauth.WithAzureClientAssertion(testAzureApp, testAzureTenant, testAzureClient, nil)},
	}
	for name, options := range invalid {
		if _, err := oidcauth.New(options...); err == nil {
			t.Errorf("%s: New succeeded, want an error", name)
		}
	}
}
