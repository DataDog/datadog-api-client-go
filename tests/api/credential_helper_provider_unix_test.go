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
	"sync"
	"testing"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	credhelperauth "github.com/DataDog/datadog-api-client-go/v2/auth/credhelper"
)

const (
	credHelperOrgA = "11111111-1111-4111-8111-111111111111"
	credHelperOrgB = "22222222-2222-4222-8222-222222222222"
	credHelperSite = "datadoghq.eu"
)

// credHelperOrgs is what the fake helper resolves a request's org to.
var credHelperOrgs = map[string]string{"1000001": credHelperOrgA, "1000002": credHelperOrgB}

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
	log, _ := os.OpenFile(filepath.Join(dir, "log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	fmt.Fprintf(log, "%s %s %s\n", os.Getenv("FAKE_HELPER_NAME"), verb, input)
	log.Close()
	if verb == "erase" {
		return 0
	}

	var request credhelperauth.Request
	if err := json.Unmarshal(input, &request); err != nil {
		fmt.Fprintln(os.Stderr, "bad request")
		return 2
	}
	orgUUID := request.Spec.OrgUUID
	if orgUUID == "" {
		if orgUUID = credHelperOrgs[request.Spec.Org]; orgUUID == "" {
			fmt.Fprintln(os.Stderr, "unknown org")
			return 2
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "log"))
	calls := strings.Count(string(data), " get ")
	status := map[string]any{
		"token":               fmt.Sprintf("helper-token-%d", calls),
		"tokenType":           "Bearer",
		"expirationTimestamp": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		"site":                request.Spec.Site,
		"orgUUID":             orgUUID,
	}
	credential := map[string]any{"apiVersion": request.APIVersion, "kind": "Credential", "status": status}
	switch mode {
	case "site-mismatch":
		status["site"] = "evil.example"
	case "org-mismatch":
		if orgUUID == credHelperOrgA && request.Spec.OrgUUID != "" {
			status["orgUUID"] = credHelperOrgB
		} else if request.Spec.OrgUUID != "" {
			status["orgUUID"] = credHelperOrgA
		}
	case "org-not-uuid":
		status["orgUUID"] = "not-a-uuid"
	case "expired":
		status["expirationTimestamp"] = time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	case "no-expiration":
		delete(status, "expirationTimestamp")
	case "wrong-version":
		credential["apiVersion"] = "credentials.datadoghq.com/v0"
	case "wrong-kind":
		credential["kind"] = "Secret"
	case "not-bearer":
		status["tokenType"] = "Basic"
	case "no-token":
		status["token"] = ""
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

type credHelperCall struct {
	helper, verb string
	spec         map[string]any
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
	for _, name := range []string{"DD_SITE", "DD_ORG", "DD_ORG_UUID", "DD_CREDENTIAL_HELPER"} {
		t.Setenv(name, "")
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CREDHELPER_FAKE_DIR", state)
	t.Setenv("CREDHELPER_FAKE_MODE", mode)
	return &credHelperFixture{t: t, dir: state}
}

func (f *credHelperFixture) calls() []credHelperCall {
	f.t.Helper()
	data, _ := os.ReadFile(filepath.Join(f.dir, "log"))
	var calls []credHelperCall
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, " ", 3)
		var request struct {
			Spec map[string]any `json:"spec"`
		}
		if err := json.Unmarshal([]byte(fields[2]), &request); err != nil {
			f.t.Fatal(err)
		}
		calls = append(calls, credHelperCall{helper: fields[0], verb: fields[1], spec: request.Spec})
	}
	return calls
}

func (f *credHelperFixture) lastSpec() map[string]any {
	f.t.Helper()
	calls := f.calls()
	if len(calls) == 0 {
		f.t.Fatal("the helper did not run")
	}
	return calls[len(calls)-1].spec
}

func newCredHelperProvider(t *testing.T, options ...credhelperauth.Option) *credhelperauth.Provider {
	t.Helper()
	if len(options) == 0 {
		options = []credhelperauth.Option{credhelperauth.WithOrgUUID(credHelperOrgA)}
	}
	options = append([]credhelperauth.Option{credhelperauth.WithHelper("fake"), credhelperauth.WithSite(credHelperSite)}, options...)
	provider, err := credhelperauth.New(options...)
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func assertSpec(t *testing.T, got map[string]any, want map[string]any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("request spec = %v, want %v", got, want)
	}
}

func TestCredentialHelperRequestShape(t *testing.T) {
	t.Run("org UUID", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		status, err := newCredHelperProvider(t).Credential(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if status.Token != "helper-token-1" || status.ExpirationTimestamp == nil || status.OrgUUID != credHelperOrgA {
			t.Fatalf("unexpected credential: %+v", status)
		}
		calls := f.calls()
		if len(calls) != 1 || calls[0].helper != "fake" || calls[0].verb != "get" {
			t.Fatalf("calls = %+v", calls)
		}
		data, _ := os.ReadFile(filepath.Join(f.dir, "log"))
		if !strings.Contains(string(data), `"apiVersion":"credentials.datadoghq.com/v1alpha1","kind":"CredentialRequest"`) {
			t.Fatalf("request = %s", data)
		}
		assertSpec(t, calls[0].spec, map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgA})
	})
	t.Run("org and org UUID are both sent", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		provider := newCredHelperProvider(t, credhelperauth.WithOrg("1000001"), credhelperauth.WithOrgUUID(credHelperOrgA))
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgA, "org": "1000001"})
	})
}

func TestCredentialHelperOrgPinning(t *testing.T) {
	t.Run("the first credential's org UUID is sent from then on", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		provider := newCredHelperProvider(t, credhelperauth.WithOrg("1000002"))
		if got := provider.OrgUUID(); got != "" {
			t.Fatalf("OrgUUID before the first credential = %q", got)
		}
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "org": "1000002"})
		if got := provider.OrgUUID(); got != credHelperOrgB {
			t.Fatalf("OrgUUID = %q, want the resolved org", got)
		}
		if got := provider.DelegatedTokenConfig().OrgUUID; got != credHelperOrgB {
			t.Fatalf("DelegatedTokenConfig().OrgUUID = %q", got)
		}
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgB})
		if err := provider.Erase(context.Background()); err != nil {
			t.Fatal(err)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgB})
	})
	t.Run("a helper that switches orgs after pinning is refused", func(t *testing.T) {
		newCredHelperFixture(t, "org-mismatch")
		provider := newCredHelperProvider(t, credhelperauth.WithOrg("1000002"))
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		_, err := provider.Credential(context.Background())
		if err == nil || !strings.Contains(err.Error(), "different org") {
			t.Fatalf("err = %v", err)
		}
		if provider.OrgUUID() != credHelperOrgB {
			t.Fatalf("pinned org changed to %q", provider.OrgUUID())
		}
	})
	t.Run("concurrent first requests pin one org", func(t *testing.T) {
		newCredHelperFixture(t, "")
		provider := newCredHelperProvider(t, credhelperauth.WithOrg("1000001"))
		var wg sync.WaitGroup
		errs := make(chan error, 4)
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := provider.Credential(context.Background())
				errs <- err
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatal(err)
			}
		}
		if provider.OrgUUID() != credHelperOrgA {
			t.Fatalf("OrgUUID = %q", provider.OrgUUID())
		}
	})
	t.Run("an org the helper can't resolve reports its stderr", func(t *testing.T) {
		newCredHelperFixture(t, "")
		_, err := newCredHelperProvider(t, credhelperauth.WithOrg("999")).Credential(context.Background())
		if err == nil || !strings.Contains(err.Error(), "unknown org") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestCredentialHelperEnvironment(t *testing.T) {
	t.Run("nothing configured", func(t *testing.T) {
		newCredHelperFixture(t, "")
		t.Setenv("DD_SITE", credHelperSite)
		t.Setenv("DD_ORG_UUID", credHelperOrgA)
		if _, err := credhelperauth.New(); !errors.Is(err, credhelperauth.ErrNotConfigured) {
			t.Fatalf("err = %v, want ErrNotConfigured", err)
		}
	})
	t.Run("the environment is used when no option is passed", func(t *testing.T) {
		f := newCredHelperFixture(t, "", "env")
		t.Setenv("DD_CREDENTIAL_HELPER", "env")
		t.Setenv("DD_SITE", credHelperSite)
		t.Setenv("DD_ORG_UUID", credHelperOrgA)
		t.Setenv("DD_ORG", "1000002")
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		if provider.Site() != credHelperSite || provider.OrgUUID() != credHelperOrgA {
			t.Fatalf("site %q org %q", provider.Site(), provider.OrgUUID())
		}
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		if calls := f.calls(); len(calls) != 1 || calls[0].helper != "env" {
			t.Fatalf("calls = %+v", calls)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgA})
	})
	t.Run("DD_ORG is used when DD_ORG_UUID is unset", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		t.Setenv("DD_CREDENTIAL_HELPER", "fake")
		t.Setenv("DD_SITE", credHelperSite)
		t.Setenv("DD_ORG", "1000002")
		provider, err := credhelperauth.New()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "org": "1000002"})
		if provider.OrgUUID() != credHelperOrgB {
			t.Fatalf("OrgUUID = %q", provider.OrgUUID())
		}
	})
	t.Run("options and the environment never mix", func(t *testing.T) {
		f := newCredHelperFixture(t, "", "env", "fake")
		t.Setenv("DD_CREDENTIAL_HELPER", "env")
		t.Setenv("DD_SITE", "datadoghq.com")
		t.Setenv("DD_ORG_UUID", credHelperOrgB)
		provider := newCredHelperProvider(t)
		if _, err := provider.Credential(context.Background()); err != nil {
			t.Fatal(err)
		}
		if calls := f.calls(); len(calls) != 1 || calls[0].helper != "fake" {
			t.Fatalf("calls = %+v", calls)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgA})

		_, err := credhelperauth.New(credhelperauth.WithHelper("fake"))
		if err == nil || errors.Is(err, credhelperauth.ErrNotConfigured) || !strings.Contains(err.Error(), "WithSite") {
			t.Fatalf("err = %v, want a missing site error", err)
		}
	})
	t.Run("an incomplete environment is an error", func(t *testing.T) {
		newCredHelperFixture(t, "")
		t.Setenv("DD_CREDENTIAL_HELPER", "fake")
		t.Setenv("DD_ORG_UUID", credHelperOrgA)
		_, err := credhelperauth.New()
		if err == nil || errors.Is(err, credhelperauth.ErrNotConfigured) || !strings.Contains(err.Error(), "DD_SITE") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestCredentialHelperValidation(t *testing.T) {
	newCredHelperFixture(t, "")
	for name, options := range map[string][]credhelperauth.Option{
		"no helper":         {credhelperauth.WithSite(credHelperSite), credhelperauth.WithOrgUUID(credHelperOrgA)},
		"helper with /":     {credhelperauth.WithHelper("../fake"), credhelperauth.WithSite(credHelperSite), credhelperauth.WithOrgUUID(credHelperOrgA)},
		"helper with \\":    {credhelperauth.WithHelper(`a\fake`), credhelperauth.WithSite(credHelperSite), credhelperauth.WithOrgUUID(credHelperOrgA)},
		"no site":           {credhelperauth.WithHelper("fake"), credhelperauth.WithOrgUUID(credHelperOrgA)},
		"no org":            {credhelperauth.WithHelper("fake"), credhelperauth.WithSite(credHelperSite)},
		"org UUID not UUID": {credhelperauth.WithHelper("fake"), credhelperauth.WithSite(credHelperSite), credhelperauth.WithOrgUUID("org-uuid-123")},
	} {
		_, err := credhelperauth.New(options...)
		if err == nil || errors.Is(err, credhelperauth.ErrNotConfigured) {
			t.Fatalf("%s: err = %v, want a configuration error", name, err)
		}
		if strings.Contains(err.Error(), "org-uuid-123") {
			t.Fatalf("%s: error leaks the org UUID: %v", name, err)
		}
	}
}

func TestCredentialHelperRejectsCredentials(t *testing.T) {
	modes := []string{"site-mismatch", "org-mismatch", "org-not-uuid", "expired", "wrong-version", "wrong-kind", "not-bearer", "no-token", "bad-json"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			newCredHelperFixture(t, mode)
			_, err := newCredHelperProvider(t).Credential(context.Background())
			if err == nil {
				t.Fatal("expected the credential to be rejected")
			}
			for _, leak := range []string{"helper-token", credHelperOrgA, credHelperOrgB, "not-a-uuid", "evil.example", "v0", "Secret", "Basic"} {
				if strings.Contains(err.Error(), leak) {
					t.Fatalf("error leaks %q: %v", leak, err)
				}
			}
		})
	}
}

func TestCredentialHelperFailures(t *testing.T) {
	t.Run("a failed helper reports stderr, never stdout", func(t *testing.T) {
		newCredHelperFixture(t, "fail")
		_, err := newCredHelperProvider(t).Credential(context.Background())
		if err == nil || !strings.Contains(err.Error(), "no identity mapping for this org") || strings.Contains(err.Error(), "helper-token") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("stderr is truncated to 1 KiB", func(t *testing.T) {
		newCredHelperFixture(t, "noisy")
		_, err := newCredHelperProvider(t).Credential(context.Background())
		if err == nil || strings.Count(err.Error(), "x") > 1100 || !strings.HasSuffix(err.Error(), "...") {
			t.Fatalf("err has %d bytes", len(fmt.Sprint(err)))
		}
	})
	t.Run("a missing helper", func(t *testing.T) {
		newCredHelperFixture(t, "")
		provider, err := credhelperauth.New(credhelperauth.WithHelper("missing"), credhelperauth.WithSite(credHelperSite), credhelperauth.WithOrgUUID(credHelperOrgA))
		if err != nil {
			t.Fatal(err)
		}
		_, err = provider.Credential(context.Background())
		if err == nil || !strings.Contains(err.Error(), "datadog-credential-missing not found on PATH") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a stalled helper stops at the caller's deadline", func(t *testing.T) {
		newCredHelperFixture(t, "sleep")
		provider := newCredHelperProvider(t)
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := provider.Credential(ctx)
		if err == nil || !strings.Contains(err.Error(), "did not finish") {
			t.Fatalf("err = %v", err)
		}
		if elapsed := time.Since(start); elapsed > 10*time.Second {
			t.Fatalf("took %s", elapsed)
		}
	})
	t.Run("erase sends the request", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		if err := newCredHelperProvider(t, credhelperauth.WithOrgUUID(credHelperOrgB)).Erase(context.Background()); err != nil {
			t.Fatal(err)
		}
		if calls := f.calls(); len(calls) != 1 || calls[0].verb != "erase" {
			t.Fatalf("calls = %+v", calls)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgB})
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
	ctx := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": credHelperSite})
	ctx = context.WithValue(ctx, datadog.ContextDelegatedToken, &datadog.DelegatedTokenCredentials{})
	client := datadog.NewAPIClient(config)
	return client, ctx
}

func credHelperOKHandler(authorizations *[]string) http.HandlerFunc {
	var mu sync.Mutex
	return func(w http.ResponseWriter, r *http.Request) {
		if authorizations != nil {
			mu.Lock()
			*authorizations = append(*authorizations, r.Header.Get("Authorization"))
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": []}`))
	}
}

func TestCredentialHelperDelegatedTokenConfig(t *testing.T) {
	t.Run("API requests use the helper's token and reuse it until refresh", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		provider := newCredHelperProvider(t)
		var authorizations []string
		client, ctx := credHelperAPI(t, credHelperOKHandler(&authorizations))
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
		if calls := f.calls(); len(calls) != 1 {
			t.Fatalf("calls = %+v, want one get", calls)
		}
		creds := ctx.Value(datadog.ContextDelegatedToken).(*datadog.DelegatedTokenCredentials)
		if creds.Expiration.Before(time.Now().Add(50 * time.Minute)) {
			t.Fatalf("expiration %s has a margin subtracted", creds.Expiration)
		}
	})
	t.Run("an org-only provider pins the org across API requests", func(t *testing.T) {
		f := newCredHelperFixture(t, "no-expiration")
		provider := newCredHelperProvider(t, credhelperauth.WithOrg("1000001"))
		client, ctx := credHelperAPI(t, credHelperOKHandler(nil))
		client.Cfg.DelegatedTokenConfig = provider.DelegatedTokenConfig()
		roles := datadogV2.NewRolesApi(client)
		for range 2 {
			if _, _, err := roles.ListRoles(ctx); err != nil {
				t.Fatal(err)
			}
		}
		calls := f.calls()
		if len(calls) != 2 {
			t.Fatalf("calls = %+v, want two gets", calls)
		}
		assertSpec(t, calls[0].spec, map[string]any{"site": credHelperSite, "org": "1000001"})
		assertSpec(t, calls[1].spec, map[string]any{"site": credHelperSite, "orgUUID": credHelperOrgA})
		if creds := ctx.Value(datadog.ContextDelegatedToken).(*datadog.DelegatedTokenCredentials); creds.OrgUUID != credHelperOrgA {
			t.Fatalf("credentials org = %q", creds.OrgUUID)
		}
	})
	t.Run("a credential without an expiration is fetched for every request", func(t *testing.T) {
		f := newCredHelperFixture(t, "no-expiration")
		provider := newCredHelperProvider(t)
		client, ctx := credHelperAPI(t, credHelperOKHandler(nil))
		client.Cfg.DelegatedTokenConfig = provider.DelegatedTokenConfig()
		roles := datadogV2.NewRolesApi(client)
		for range 2 {
			if _, _, err := roles.ListRoles(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if calls := f.calls(); len(calls) != 2 {
			t.Fatalf("calls = %+v, want two gets", calls)
		}
	})
	t.Run("the helper is not run unless the client sends the token over https to the site", func(t *testing.T) {
		custom := func(protocol, name string) context.Context {
			ctx := context.WithValue(context.Background(), datadog.ContextServerIndex, 1)
			return context.WithValue(ctx, datadog.ContextServerVariables, map[string]string{"protocol": protocol, "name": name})
		}
		for name, ctx := range map[string]context.Context{
			"another site":           context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": "datadoghq.com"}),
			"the default US1 server": context.Background(),
			"a lookalike suffix":     custom("https", "api.datadoghq.eu.evil.example"),
			"a lookalike prefix":     custom("https", "evildatadoghq.eu"),
			"plain http":             custom("http", "api.datadoghq.eu"),
		} {
			f := newCredHelperFixture(t, "")
			provider := newCredHelperProvider(t)
			_, err := provider.Authenticate(ctx, provider.DelegatedTokenConfig())
			if err == nil || !strings.Contains(err.Error(), "refusing") {
				t.Fatalf("%s: err = %v", name, err)
			}
			if calls := f.calls(); len(calls) != 0 {
				t.Fatalf("%s: helper ran: %+v", name, calls)
			}
		}
		for name, ctx := range map[string]context.Context{
			"the site itself":                 custom("https", "datadoghq.eu"),
			"a subdomain":                     custom("https", "api.datadoghq.eu"),
			"mixed case and an explicit port": custom("https", "API.DatadogHQ.eu:443"),
		} {
			newCredHelperFixture(t, "")
			provider := newCredHelperProvider(t)
			if _, err := provider.Authenticate(ctx, provider.DelegatedTokenConfig()); err != nil {
				t.Fatalf("%s: err = %v", name, err)
			}
		}
	})
	t.Run("a custom site works end to end", func(t *testing.T) {
		const site = "dd.custom.example"
		f := newCredHelperFixture(t, "")
		provider, err := credhelperauth.New(credhelperauth.WithHelper("fake"), credhelperauth.WithSite(site), credhelperauth.WithOrgUUID(credHelperOrgA))
		if err != nil {
			t.Fatal(err)
		}
		var authorizations []string
		client, ctx := credHelperAPI(t, credHelperOKHandler(&authorizations))
		ctx = context.WithValue(ctx, datadog.ContextServerIndex, 2)
		ctx = context.WithValue(ctx, datadog.ContextServerVariables, map[string]string{"site": site})
		client.Cfg.DelegatedTokenConfig = provider.DelegatedTokenConfig()
		if _, _, err := datadogV2.NewRolesApi(client).ListRoles(ctx); err != nil {
			t.Fatal(err)
		}
		if len(authorizations) != 1 || authorizations[0] != "Bearer helper-token-1" {
			t.Fatalf("authorizations = %v", authorizations)
		}
		assertSpec(t, f.lastSpec(), map[string]any{"site": site, "orgUUID": credHelperOrgA})
	})
	t.Run("a configuration for another org is refused", func(t *testing.T) {
		f := newCredHelperFixture(t, "")
		provider := newCredHelperProvider(t)
		ctx := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": credHelperSite})
		config := provider.DelegatedTokenConfig()
		config.OrgUUID = credHelperOrgB
		if _, err := provider.Authenticate(ctx, config); err == nil {
			t.Fatal("expected an org mismatch to be refused")
		}
		if calls := f.calls(); len(calls) != 0 {
			t.Fatalf("helper ran: %+v", calls)
		}
	})
}
