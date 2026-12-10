package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	oidcauth "github.com/DataDog/datadog-api-client-go/v2/auth/oidc"
	oidctoken "github.com/DataDog/datadog-api-client-go/v2/auth/oidc/token"
)

const testGCPServiceAccount = "workload@project.iam.gserviceaccount.com"

func TestOIDCGCPMetadataRequestsDatadogAudience(t *testing.T) {
	t.Setenv("GCE_METADATA_HOST", "")
	token := oidcScopedToken(t, "1234567890")
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) { return http.StatusOK, token })

	proof, err := newOIDCSourceProvider(t, client, oidcauth.WithGCPMetadata("")).ProofContext(context.Background(), testOrgUUID)
	if err != nil {
		t.Fatalf("building proof: %v", err)
	}
	if proof != "oidc-"+token {
		t.Fatalf("proof = %q, want oidc-<token>", proof)
	}
	request := (*seen)[0]
	if request.host != "metadata.google.internal" || request.path != "/computeMetadata/v1/instance/service-accounts/default/identity" {
		t.Errorf("request went to %s%s, want the default account's identity on metadata.google.internal", request.host, request.path)
	}
	if request.query.Get("audience") != "datadog/"+testOrgUUID || request.query.Get("format") != "full" {
		t.Errorf("query = %v, want the Datadog audience in full format", request.query)
	}
	if request.header.Get("Metadata-Flavor") != "Google" {
		t.Error("Metadata-Flavor header missing")
	}
}

func TestOIDCGCPMetadataSelectsServiceAccountAndHost(t *testing.T) {
	t.Setenv("GCE_METADATA_HOST", "metadata.test:8080")
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) { return http.StatusOK, oidcScopedToken(t, "1") })

	if _, err := newOIDCSourceProvider(t, client, oidcauth.WithGCPMetadata(testGCPServiceAccount)).Proof(testOrgUUID); err != nil {
		t.Fatalf("building proof: %v", err)
	}
	if request := (*seen)[0]; request.host != "metadata.test:8080" || !strings.HasSuffix(request.path, "/service-accounts/"+testGCPServiceAccount+"/identity") {
		t.Errorf("request went to %s%s, want the selected account on GCE_METADATA_HOST", request.host, request.path)
	}
}

func TestOIDCGCPImpersonationMintsTokenForServiceAccount(t *testing.T) {
	token := oidcScopedToken(t, "1234567890")
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusOK, oidcJSON(t, map[string]string{"token": token})
	})
	accessToken := func(context.Context) (string, error) { return "caller-access-token", nil }

	proof, err := newOIDCSourceProvider(t, client, oidcauth.WithGCPImpersonation(testGCPServiceAccount, accessToken)).Proof(testOrgUUID)
	if err != nil {
		t.Fatalf("building proof: %v", err)
	}
	if proof != "oidc-"+token {
		t.Fatalf("proof = %q, want oidc-<token>", proof)
	}
	request := (*seen)[0]
	if request.host != "iamcredentials.googleapis.com" || request.path != "/v1/projects/-/serviceAccounts/"+testGCPServiceAccount+":generateIdToken" {
		t.Errorf("request went to %s%s, want generateIdToken for the service account", request.host, request.path)
	}
	if request.header.Get("Authorization") != "Bearer caller-access-token" {
		t.Error("access token not sent as a bearer token")
	}
	var body struct {
		Audience     string `json:"audience"`
		IncludeEmail bool   `json:"includeEmail"`
	}
	if err := json.Unmarshal([]byte(request.body), &body); err != nil || body.Audience != "datadog/"+testOrgUUID || !body.IncludeEmail {
		t.Errorf("body = %s, want the Datadog audience with includeEmail", request.body)
	}
}

func TestOIDCGCPImpersonationReportsOnlyTheErrorStatus(t *testing.T) {
	client, _ := oidcSourceServer(t, func(oidcSourceRequest) (int, string) {
		return http.StatusForbidden, `{"error":{"code":403,"message":"Permission denied on ` + testGCPServiceAccount + `","status":"PERMISSION_DENIED"}}`
	})
	accessToken := func(context.Context) (string, error) { return "caller-access-token", nil }

	_, err := newOIDCSourceProvider(t, client, oidcauth.WithGCPImpersonation(testGCPServiceAccount, accessToken)).Proof(testOrgUUID)
	if err == nil || !strings.Contains(err.Error(), "PERMISSION_DENIED") {
		t.Fatalf("error = %v, want the PERMISSION_DENIED status", err)
	}
	for _, leaked := range []string{testGCPServiceAccount, "caller-access-token", "Permission denied"} {
		if strings.Contains(err.Error(), leaked) {
			t.Errorf("error %q leaks %q", err, leaked)
		}
	}
}

func TestOIDCNewValidatesGCPOptions(t *testing.T) {
	accessToken := func(context.Context) (string, error) { return "", nil }
	invalid := map[string][]oidcauth.Option{
		"two sources":                {oidcauth.WithTokenEnv("TOKEN"), oidcauth.WithGCPMetadata("")},
		"impersonation without SA":   {oidcauth.WithGCPImpersonation("", accessToken)},
		"impersonation without auth": {oidcauth.WithGCPImpersonation(testGCPServiceAccount, nil)},
	}
	for name, options := range invalid {
		if _, err := oidcauth.New(options...); err == nil {
			t.Errorf("%s: New succeeded, want an error", name)
		}
	}
}

func TestOIDCProofContextHonorsCancellation(t *testing.T) {
	client, _ := oidcSourceServer(t, func(oidcSourceRequest) (int, string) { return http.StatusOK, oidcScopedToken(t, "1") })
	token := oidcScopedToken(t, "1")
	path := t.TempDir() + "/token"
	oidcWriteToken(t, path, token)
	t.Setenv("OIDC_CANCELED_TOKEN", token)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, option := range map[string]oidcauth.Option{
		"gcp_metadata": oidcauth.WithGCPMetadata(""),
		"token_file":   oidcauth.WithTokenFile(path),
		"token_env":    oidcauth.WithTokenEnv("OIDC_CANCELED_TOKEN"),
	} {
		if _, err := newOIDCSourceProvider(t, client, option).ProofContext(ctx, testOrgUUID); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error = %v, want context.Canceled", name, err)
		}
	}
	if _, err := newOIDCSourceProvider(t, client, oidcauth.WithTokenFile(path)).ProofContext(nil, testOrgUUID); err == nil {
		t.Error("nil context succeeded, want an error")
	}
}

func TestOIDCTokenGCPMetadataStandalone(t *testing.T) {
	t.Setenv("GCE_METADATA_HOST", "")
	token := oidcScopedToken(t, "1234567890")
	client, seen := oidcSourceServer(t, func(oidcSourceRequest) (int, string) { return http.StatusOK, token })

	provider, err := oidctoken.New(oidctoken.WithHTTPClient(client), oidctoken.WithGCPMetadata(""))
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
	if request := (*seen)[0]; request.host != "metadata.google.internal" || request.header.Get("Metadata-Flavor") != "Google" {
		t.Errorf("unexpected metadata request: host=%s flavor=%q", request.host, request.header.Get("Metadata-Flavor"))
	}
}
