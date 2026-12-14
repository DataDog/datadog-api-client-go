// Create an OpenAI Audit Logs integration account returns "Created" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	body := datadogV2.OpenAIAuditLogsIntegrationAccountCreateRequest{
		Data: datadogV2.OpenAIAuditLogsIntegrationAccountCreateData{
			Attributes: datadogV2.OpenAIAuditLogsIntegrationAccountCreateAttributes{
				Name: "openai-audit-logs-acme",
				Authentication: datadogV2.OpenAIAuditLogsIntegrationAccountAuthenticationRequest{
					OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest: &datadogV2.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest{
						AuthType: datadogV2.OPENAIAUDITLOGSINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
						Token:    "your-token",
					}},
				Dataflows: datadogV2.OpenAIAuditLogsIntegrationDataflowsRequest{
					OpenaiAuditLogs: datadogV2.OpenAIAuditLogsAuditLogsIntegrationDataflowRequest{
						Enabled: true,
					},
				},
			},
			Type: datadogV2.INTEGRATIONACCOUNTTYPE_INTEGRATION_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateOpenAIAuditLogsIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOpenAIAuditLogsIntegrationApi(apiClient)
	resp, r, err := api.CreateOpenAIAuditLogsIntegrationAccount(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenAIAuditLogsIntegrationApi.CreateOpenAIAuditLogsIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OpenAIAuditLogsIntegrationApi.CreateOpenAIAuditLogsIntegrationAccount`:\n%s\n", responseContent)
}
