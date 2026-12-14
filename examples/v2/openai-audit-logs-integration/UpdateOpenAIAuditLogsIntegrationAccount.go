// Update an OpenAI Audit Logs integration account returns "OK" response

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
	body := datadogV2.OpenAIAuditLogsIntegrationAccountUpdateRequest{
		Data: datadogV2.OpenAIAuditLogsIntegrationAccountUpdateData{
			Attributes: datadogV2.OpenAIAuditLogsIntegrationAccountUpdateAttributes{
				Name: datadog.PtrString("openai-audit-logs-acme"),
				Authentication: &datadogV2.OpenAIAuditLogsIntegrationAccountAuthenticationUpdate{
					OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate: &datadogV2.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate{
						AuthType: datadogV2.OPENAIAUDITLOGSINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
						Token:    datadog.PtrString("your-token"),
					}},
				Dataflows: &datadogV2.OpenAIAuditLogsIntegrationDataflowsRequest{
					OpenaiAuditLogs: datadogV2.OpenAIAuditLogsAuditLogsIntegrationDataflowRequest{
						Enabled: true,
					},
				},
			},
			Id:   "4c7e9a21-6f3d-4b8e-a5c2-9d1e7f0b3a64",
			Type: datadogV2.INTEGRATIONACCOUNTTYPE_INTEGRATION_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateOpenAIAuditLogsIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOpenAIAuditLogsIntegrationApi(apiClient)
	resp, r, err := api.UpdateOpenAIAuditLogsIntegrationAccount(ctx, "account_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenAIAuditLogsIntegrationApi.UpdateOpenAIAuditLogsIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OpenAIAuditLogsIntegrationApi.UpdateOpenAIAuditLogsIntegrationAccount`:\n%s\n", responseContent)
}
