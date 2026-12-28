//go:build unix

package api

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	credhelperauth "github.com/DataDog/datadog-api-client-go/v2/auth/credhelper"
)

const (
	credHelperOrgA = "11111111-1111-4111-8111-111111111111"
	credHelperOrgB = "22222222-2222-4222-8222-222222222222"
)

// TestCredentialHelperFakeProcess is the fake helper: scripts on PATH re-run the test binary with CREDHELPER_FAKE=1.
func TestCredentialHelperFakeProcess(t *testing.T) {
	if os.Getenv("CREDHELPER_FAKE") != "1" {
		return
	}
	os.Exit(runFakeCredentialHelper())
}

func runFakeCredentialHelper() int {
	args := os.Args
	for i, arg := range args {
		if arg == "--" {
			args = args[i+1:]
			break
		}
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: get|erase")
		return 2
	}
	verb, dir, mode := args[0], os.Getenv("CREDHELPER_FAKE_DIR"), os.Getenv("CREDHELPER_FAKE_MODE")
	input, _ := io.ReadAll(os.Stdin)
	_ = os.WriteFile(filepath.Join(dir, "request.json"), input, 0o600)
	log, _ := os.OpenFile(filepath.Join(dir, "log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	fmt.Fprintf(log, "%s %s\n", os.Getenv("FAKE_HELPER_NAME"), verb)
	log.Close()
	data, _ := os.ReadFile(filepath.Join(dir, "log"))
	calls := strings.Count(string(data), " get\n")
	if verb == "erase" {
		return 0
	}

	var request credhelperauth.Request
	if err := json.Unmarshal(input, &request); err != nil {
		fmt.Fprintln(os.Stderr, "bad request")
		return 2
	}
	expiration := time.Now().Add(time.Hour).UTC()
	status := map[string]any{
		"token":               fmt.Sprintf("helper-token-%d", calls),
		"tokenType":           "Bearer",
		"expirationTimestamp": expiration.Format(time.RFC3339),
		"site":                request.Spec.Site,
		"orgUUID":             request.Spec.OrgUUID,
	}
	credential := map[string]any{"apiVersion": request.APIVersion, "kind": "Credential", "status": status}
	switch mode {
	case "site-mismatch":
		status["site"] = "datadoghq.com"
	case "org-mismatch":
		status["orgUUID"] = credHelperOrgB
	case "expired":
		status["expirationTimestamp"] = time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	case "no-expiration":
		delete(status, "expirationTimestamp")
	case "wrong-version":
		credential["apiVersion"] = "credentials.datadoghq.com/v0"
	case "not-bearer":
		status["tokenType"] = "Basic"
	case "bad-json":
		fmt.Print(`{"apiVersion": "helper-token-1"`)
		return 0
	case "fail":
		_ = json.NewEncoder(os.Stdout).Encode(credential)
		fmt.Fprintln(os.Stderr, "no identity mapping for this org")
		return 1
	case "noisy":
		fmt.Fprint(os.Stderr, strings.Repeat("x", 4096))
		return 1
	case "sleep":
		time.Sleep(30 * time.Second)
	}
	_ = json.NewEncoder(os.Stdout).Encode(credential)
	return 0
}

type credHelperFixture struct {
	t   *testing.T
	dir string
}

func newCredHelperFixture(t *testing.T, mode string, names ...string) *credHelperFixture {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin, state := t.TempDir(), t.TempDir()
	if len(names) == 0 {
		names = []string{"fake"}
	}
	for _, name := range names {
		script := fmt.Sprintf("#!/bin/sh\nCREDHELPER_FAKE=1 FAKE_HELPER_NAME=%s exec %q -test.run='^TestCredentialHelperFakeProcess$' -- \"$@\"\n", name, executable)
		if err := os.WriteFile(filepath.Join(bin, "datadog-credential-"+name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	home := t.TempDir()
	for _, name := range []string{"DD_SITE", "DD_ORG", "DD_ORG_UUID", "DD_CREDENTIAL_HELPER", "DD_CREDENTIAL_CONFIG"} {
		t.Setenv(name, "")
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CREDHELPER_FAKE_DIR", state)
	t.Setenv("CREDHELPER_FAKE_MODE", mode)
	return &credHelperFixture{t: t, dir: state}
}

func (f *credHelperFixture) writeConfig(config string) {
	f.t.Helper()
	path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "datadog", "credentials.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func (f *credHelperFixture) calls() []string {
	data, _ := os.ReadFile(filepath.Join(f.dir, "log"))
	return strings.Fields(strings.ReplaceAll(strings.TrimSpace(string(data)), " ", ":"))
}

func (f *credHelperFixture) request() map[string]any {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, "request.json"))
	if err != nil {
		f.t.Fatal(err)
	}
	var request map[string]any
	if err := json.Unmarshal(data, &request); err != nil {
		f.t.Fatal(err)
	}
	return request
}

const credHelperTwoOrgConfig = `{
  "default": "a",
  "credsStore": "fake",
  "sites": {
    "datadoghq.eu": {
      "options": {"datacenter": "eu1", "profile": "site"},
      "orgs": {
        "1000001": {"aliases": ["a"], "orgUUID": "` + credHelperOrgA + `", "options": {"profile": "org"}},
        "1000002": {"aliases": ["b"], "orgUUID": "` + credHelperOrgB + `", "audience": "datadog/custom"}
      }
    }
  }
}`

func TestCredentialHelperRequestShape(t *testing.T) {
	f := newCredHelperFixture(t, "")
	f.writeConfig(credHelperTwoOrgConfig)
	provider, err := credhelperauth.New(credhelperauth.WithOrg("a"))
	if err != nil {
		t.Fatal(err)
	}
	status, err := provider.Credential(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.Token != "helper-token-1" || status.ExpirationTimestamp == nil {
		t.Fatalf("unexpected credential: %+v", status)
	}
	want := map[string]any{
		"apiVersion": "credentials.datadoghq.com/v1alpha1",
		"kind":       "CredentialRequest",
		"spec": map[string]any{
			"site":     "datadoghq.eu",
			"orgID":    "1000001",
			"orgUUID":  credHelperOrgA,
			"audience": "datadog/" + credHelperOrgA,
			"options":  map[string]any{"datacenter": "eu1", "profile": "org"},
		},
	}
	if got := f.request(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("request = %v, want %v", got, want)
	}
	if got := f.calls(); len(got) != 1 || got[0] != "fake:get" {
		t.Fatalf("calls = %v", got)
	}
}

func TestCredentialHelperSelection(t *testing.T) {
	t.Run("caller options win over the environment", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		f.writeConfig(credHelperTwoOrgConfig)
		t.Setenv("DD_SITE", "datadoghq.eu")
		t.Setenv("DD_ORG", "b")
		provider, err := credhelperauth.New(credhelperauth.WithOrg("1000001"))
		if err != nil {
			t.Fatal(err)
		}
		if provider.Target().OrgUUID != credHelperOrgA {
			t.Fatalf("target = %+v", provider.Target())
		}
	})
	t.Run("the environment wins over default", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		f.writeConfig(credHelperTwoOrgConfig)
		t.Setenv("DD_ORG", "b")
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		if target := provider.Target(); target.OrgUUID != credHelperOrgB || target.Audience != "datadog/custom" {
			t.Fatalf("target = %+v", target)
		}
	})
	t.Run("default applies when nothing is passed", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		if provider.Target().OrgUUID != credHelperOrgA {
			t.Fatalf("target = %+v", provider.Target())
		}
	})
	t.Run("an unconfigured UUID is usable with a site", func(t *testing.T) {
		newCredHelperFixture(t, "")
		t.Setenv("DD_CREDENTIAL_HELPER", "fake")
		provider, err := credhelperauth.New(credhelperauth.WithSite("us5.datadoghq.com"), credhelperauth.WithOrgUUID(credHelperOrgB))
		if err != nil {
			t.Fatal(err)
		}
		if target := provider.Target(); target.Site != "us5.datadoghq.com" || target.OrgUUID != credHelperOrgB || target.OrgID != "" {
			t.Fatalf("target = %+v", target)
		}
	})
	t.Run("helper precedence", func(t *testing.T) {
		config := `{"credsStore": "store", "sites": {"datadoghq.com": {"helper": "site", "orgs": {
			"1": {"aliases": ["withorg"], "orgUUID": "` + credHelperOrgA + `", "helper": "org"},
			"2": {"aliases": ["plain"], "orgUUID": "` + credHelperOrgB + `"}}}}}`
		for _, tc := range []struct{ org, env, want string }{
			{"withorg", "env", "env"},
			{"withorg", "", "org"},
			{"plain", "", "site"},
		} {
			f := newCredHelperFixture(t, "", "env", "org", "site", "store")
			f.writeConfig(config)
			t.Setenv("DD_CREDENTIAL_HELPER", tc.env)
			provider, err := credhelperauth.New(credhelperauth.WithOrg(tc.org))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := provider.Credential(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := f.calls(); len(got) != 1 || got[0] != tc.want+":get" {
				t.Fatalf("org %s env %q: calls = %v, want %s", tc.org, tc.env, got, tc.want)
			}
		}
		f := newCredHelperFixture(t, "", "store")
		f.writeConfig(`{"credsStore": "store", "sites": {"datadoghq.com": {"orgs": {"1": {"orgUUID": "` + credHelperOrgA + `"}}}}}`)
		provider, err := credhelperauth.New(credhelperauth.WithOrg("1"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		if got := f.calls(); len(got) != 1 || got[0] != "store:get" {
			t.Fatalf("calls = %v, want store", got)
		}
	})
	t.Run("nothing configured", func(t *testing.T) {
		newCredHelperFixture(t, "")
		_, err := credhelperauth.New(credhelperauth.WithOrg("1"))
		if !errors.Is(err, credhelperauth.ErrNotConfigured) {
			t.Fatalf("err = %v, want ErrNotConfigured", err)
		}
	})
	t.Run("config errors fail closed", func(t *testing.T) {
		for name, setup := range map[string]func(f *credHelperFixture){
			"missing DD_CREDENTIAL_CONFIG": func(f *credHelperFixture) {
				t.Setenv("DD_CREDENTIAL_CONFIG", filepath.Join(f.dir, "missing.json"))
			},
			"unknown field": func(f *credHelperFixture) { f.writeConfig(`{"credsStore": "fake", "extra": true}`) },
			"unknown site": func(f *credHelperFixture) {
				f.writeConfig(`{"sites": {"evil.example": {"helper": "fake", "orgs": {"1": {"orgUUID": "` + credHelperOrgA + `"}}}}}`)
			},
			"missing orgUUID": func(f *credHelperFixture) {
				f.writeConfig(`{"sites": {"datadoghq.com": {"helper": "fake", "orgs": {"1": {}}}}}`)
			},
			"helper path": func(f *credHelperFixture) { t.Setenv("DD_CREDENTIAL_HELPER", "../fake") },
		} {
			f := newCredHelperFixture(t, "")
			setup(f)
			_, err := credhelperauth.New(credhelperauth.WithSite("datadoghq.com"), credhelperauth.WithOrgUUID(credHelperOrgA))
			if err == nil || errors.Is(err, credhelperauth.ErrNotConfigured) {
				t.Fatalf("%s: err = %v, want a configuration error", name, err)
			}
		}
	})
}

func TestCredentialHelperRejectsCredentials(t *testing.T) {
	for _, mode := range []string{"site-mismatch", "org-mismatch", "expired", "wrong-version", "not-bearer", "bad-json"} {
		t.Run(mode, func(t *testing.T) {
			f := newCredHelperFixture(t, mode)
			f.writeConfig(credHelperTwoOrgConfig)
			provider, err := credhelperauth.New()
			if err != nil {
				t.Fatal(err)
			}
			_, err = provider.Credential(context.Background())
			if err == nil {
				t.Fatal("expected the credential to be rejected")
			}
			if strings.Contains(err.Error(), "helper-token") {
				t.Fatalf("error leaks the token: %v", err)
			}
		})
	}
}

func TestCredentialHelperFailures(t *testing.T) {
	t.Run("a failed helper reports stderr, never stdout", func(t *testing.T) {
		f := newCredHelperFixture(t, "fail")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		_, err = provider.Credential(context.Background())
		if err == nil || !strings.Contains(err.Error(), "no identity mapping for this org") || strings.Contains(err.Error(), "helper-token") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("stderr is truncated to 1 KiB", func(t *testing.T) {
		f := newCredHelperFixture(t, "noisy")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		_, err = provider.Credential(context.Background())
		if err == nil || strings.Count(err.Error(), "x") > 1100 || !strings.HasSuffix(err.Error(), "...") {
			t.Fatalf("err has %d bytes", len(fmt.Sprint(err)))
		}
	})
	t.Run("a missing helper", func(t *testing.T) {
		newCredHelperFixture(t, "")
		t.Setenv("DD_CREDENTIAL_HELPER", "missing")
		provider, err := credhelperauth.New(credhelperauth.WithSite("datadoghq.com"), credhelperauth.WithOrgUUID(credHelperOrgA))
		if err != nil {
			t.Fatal(err)
		}
		_, err = provider.Credential(context.Background())
		if err == nil || !strings.Contains(err.Error(), "datadog-credential-missing not found on PATH") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a stalled helper stops at the caller's deadline", func(t *testing.T) {
		f := newCredHelperFixture(t, "sleep")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err = provider.Credential(ctx)
		if err == nil || !strings.Contains(err.Error(), "did not finish") {
			t.Fatalf("err = %v", err)
		}
		if elapsed := time.Since(start); elapsed > 10*time.Second {
			t.Fatalf("took %s", elapsed)
		}
	})
	t.Run("erase sends the request", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New(credhelperauth.WithOrg("b"))
		if err != nil {
			t.Fatal(err)
		}
		if err := provider.Erase(context.Background()); err != nil {
			t.Fatal(err)
		}
		if got := f.calls(); len(got) != 1 || got[0] != "fake:erase" {
			t.Fatalf("calls = %v", got)
		}
		if spec := f.request()["spec"].(map[string]any); spec["orgUUID"] != credHelperOrgB {
			t.Fatalf("erase request = %v", spec)
		}
	})
}

// credHelperAPI serves Datadog's API over TLS while the client believes it is talking to api.datadoghq.eu.
func credHelperAPI(t *testing.T, handler http.HandlerFunc) (*datadog.APIClient, context.Context) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // test server
	config := datadog.NewConfiguration()
	config.HTTPClient = &http.Client{Transport: transport}
	config.RetryConfiguration.EnableRetry = false
	ctx := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": "datadoghq.eu"})
	ctx = context.WithValue(ctx, datadog.ContextDelegatedToken, &datadog.DelegatedTokenCredentials{})
	client := datadog.NewAPIClient(config)
	return client, ctx
}

func TestCredentialHelperDelegatedTokenConfig(t *testing.T) {
	t.Run("API requests use the helper's token and reuse it until refresh", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		var authorizations []string
		client, ctx := credHelperAPI(t, func(w http.ResponseWriter, r *http.Request) {
			authorizations = append(authorizations, r.Header.Get("Authorization"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data": []}`))
		})
		client.Cfg.DelegatedTokenConfig = provider.DelegatedTokenConfig()
		roles := datadogV2.NewRolesApi(client)
		for range 3 {
			if _, _, err := roles.ListRoles(ctx); err != nil {
				t.Fatal(err)
			}
		}
		for _, authorization := range authorizations {
			if authorization != "Bearer helper-token-1" {
				t.Fatalf("authorizations = %v", authorizations)
			}
		}
		if got := f.calls(); len(got) != 1 {
			t.Fatalf("calls = %v, want one get", got)
		}
		creds := ctx.Value(datadog.ContextDelegatedToken).(*datadog.DelegatedTokenCredentials)
		if creds.Expiration.Before(time.Now().Add(50 * time.Minute)) {
			t.Fatalf("expiration %s has a margin subtracted", creds.Expiration)
		}
	})
	t.Run("a credential without an expiration is fetched for every request", func(t *testing.T) {
		f := newCredHelperFixture(t, "no-expiration")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		client, ctx := credHelperAPI(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data": []}`))
		})
		client.Cfg.DelegatedTokenConfig = provider.DelegatedTokenConfig()
		roles := datadogV2.NewRolesApi(client)
		for range 2 {
			if _, _, err := roles.ListRoles(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if got := f.calls(); len(got) != 2 {
			t.Fatalf("calls = %v, want two gets", got)
		}
	})
	t.Run("the helper is not run for another site", func(t *testing.T) {
		for name, vars := range map[string]map[string]string{
			"another known site":     {"site": "datadoghq.com"},
			"a subdomain of US1":     {"site": "us3.datadoghq.com"},
			"the default US1 server": nil,
		} {
			f := newCredHelperFixture(t, "")
			f.writeConfig(credHelperTwoOrgConfig)
			provider, err := credhelperauth.New()
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if vars != nil {
				ctx = context.WithValue(ctx, datadog.ContextServerVariables, vars)
			}
			_, err = provider.Authenticate(ctx, provider.DelegatedTokenConfig())
			if err == nil || !strings.Contains(err.Error(), "refusing") {
				t.Fatalf("%s: err = %v", name, err)
			}
			if got := f.calls(); len(got) != 0 {
				t.Fatalf("%s: helper ran: %v", name, got)
			}
		}
		f := newCredHelperFixture(t, "")
		f.writeConfig(`{"credsStore": "fake", "sites": {"datadoghq.com": {"orgs": {"1": {"orgUUID": "` + credHelperOrgA + `"}}}}}`)
		us1, err := credhelperauth.New(credhelperauth.WithOrg("1"))
		if err != nil {
			t.Fatal(err)
		}
		us3 := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": "us3.datadoghq.com"})
		if _, err := us1.Authenticate(us3, us1.DelegatedTokenConfig()); err == nil {
			t.Fatal("expected a US1 credential to be refused for a US3 client")
		}

		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.WithValue(context.Background(), datadog.ContextServerIndex, 1)
		ctx = context.WithValue(ctx, datadog.ContextServerVariables, map[string]string{"protocol": "https", "name": "api.datadoghq.eu.evil.example"})
		if _, err := provider.Authenticate(ctx, provider.DelegatedTokenConfig()); err == nil {
			t.Fatal("expected a lookalike host to be refused")
		}
	})
	t.Run("a configuration for another org is refused", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		f.writeConfig(credHelperTwoOrgConfig)
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": "datadoghq.eu"})
		config := provider.DelegatedTokenConfig()
		config.OrgUUID = credHelperOrgB
		if _, err := provider.Authenticate(ctx, config); err == nil {
			t.Fatal("expected an org mismatch to be refused")
		}
		if got := f.calls(); len(got) != 0 {
			t.Fatalf("helper ran: %v", got)
		}
	})
}
