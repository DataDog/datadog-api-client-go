package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	oidcauth "github.com/DataDog/datadog-api-client-go/v2/auth/oidc"
)

// oidcSourceRequest is what a fake identity provider saw.
type oidcSourceRequest struct {
	host   string
	path   string
	query  url.Values
	header http.Header
	body   string
}

// oidcSourceServer stands in for a cloud identity endpoint. The returned client's transport routes every
// request to it, so tests observe the real metadata, IAM and Entra URLs a token source builds.
func oidcSourceServer(t *testing.T, respond func(oidcSourceRequest) (int, string)) (*http.Client, *[]oidcSourceRequest) {
	t.Helper()
	seen := &[]oidcSourceRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		observed := oidcSourceRequest{
			host:   request.Header.Get("X-Test-Original-Host"),
			path:   request.URL.Path,
			query:  request.URL.Query(),
			header: request.Header.Clone(),
			body:   string(body),
		}
		*seen = append(*seen, observed)
		status, response := respond(observed)
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	target, _ := url.Parse(server.URL)
	return &http.Client{Transport: oidcRoutingTransport{target: target}}, seen
}

type oidcRoutingTransport struct{ target *url.URL }

func (transport oidcRoutingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	routed := request.Clone(request.Context())
	routed.Header.Set("X-Test-Original-Host", request.URL.Host)
	routed.URL.Scheme, routed.URL.Host, routed.Host = transport.target.Scheme, transport.target.Host, transport.target.Host
	return http.DefaultTransport.RoundTrip(routed)
}

func oidcJSON(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func newOIDCSourceProvider(t *testing.T, client *http.Client, source oidcauth.Option) *oidcauth.Provider {
	t.Helper()
	provider, err := oidcauth.New(source, oidcauth.WithHTTPClient(client))
	if err != nil {
		t.Fatalf("creating provider: %v", err)
	}
	return provider
}
