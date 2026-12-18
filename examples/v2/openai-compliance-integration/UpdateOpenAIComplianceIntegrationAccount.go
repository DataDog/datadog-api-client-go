// Update an OpenAI Compliance integration account returns "OK" response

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
	body := datadogV2.OpenAIComplianceIntegrationAccountUpdateRequest{
		Data: datadogV2.OpenAIComplianceIntegrationAccountUpdateData{
			Attributes: datadogV2.OpenAIComplianceIntegrationAccountUpdateAttributes{
				Name: datadog.PtrString("openai-compliance-acme"),
				Authentication: &datadogV2.OpenAIComplianceIntegrationAccountAuthenticationUpdate{
					OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate: &datadogV2.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate{
						AuthType: datadogV2.OPENAICOMPLIANCEINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
						Token:    datadog.PtrString("your-token"),
					}},
				Settings: &datadogV2.OpenAIComplianceIntegrationAccountSettingsUpdate{
					OpenaiComplianceWorkspaceId: datadog.PtrString("11111111-aaaa-bbbb-cccc-dddddddddddd"),
				},
				Dataflows: &datadogV2.OpenAIComplianceIntegrationDataflowsRequest{
					OpenaiComplianceAuditLogs: &datadogV2.OpenAIComplianceAuditLogsIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceAuthLogs: &datadogV2.OpenAIComplianceAuthLogsIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceAppAuthLogs: &datadogV2.OpenAIComplianceAppAuthLogsIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceCodexSecurityLogs: &datadogV2.OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceAppLogs: &datadogV2.OpenAIComplianceAppLogsIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceCodexLogs: &datadogV2.OpenAIComplianceCodexLogsIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceConversationMessages: &datadogV2.OpenAIComplianceConversationMessagesIntegrationDataflowRequest{
						Enabled: true,
					},
					OpenaiComplianceAgentConsole: &datadogV2.OpenAIComplianceAgentConsoleIntegrationDataflowRequest{
						Enabled: true,
					},
				},
			},
			Id:   "6d4a9e13-2b7c-4f85-a1e9-3c0b8d5f7a26",
			Type: datadogV2.INTEGRATIONACCOUNTTYPE_INTEGRATION_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateOpenAIComplianceIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOpenAIComplianceIntegrationApi(apiClient)
	resp, r, err := api.UpdateOpenAIComplianceIntegrationAccount(ctx, "account_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenAIComplianceIntegrationApi.UpdateOpenAIComplianceIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OpenAIComplianceIntegrationApi.UpdateOpenAIComplianceIntegrationAccount`:\n%s\n", responseContent)
}
