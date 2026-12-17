package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV1"
)

func TestClaudeCodeUserAgent(t *testing.T) {
	t.Setenv("CLAUDECODE", "1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.UserAgent(); !strings.HasSuffix(got, "; ai-agent claude-code)") {
			t.Errorf("User-Agent = %q, want Claude Code identifier", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"valid":true}`)
	}))
	defer server.Close()

	cfg := datadog.NewConfiguration()
	cfg.Servers = datadog.ServerConfigurations{{URL: server.URL}}
	cfg.HTTPClient = server.Client()
	api := datadogV1.NewAuthenticationApi(datadog.NewAPIClient(cfg))
	ctx := context.WithValue(context.Background(), datadog.ContextAPIKeys, map[string]datadog.APIKey{
		"apiKeyAuth": {Key: "test-key"},
	})
	response, _, err := api.Validate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !response.GetValid() {
		t.Fatal("expected a valid API key response")
	}
}
