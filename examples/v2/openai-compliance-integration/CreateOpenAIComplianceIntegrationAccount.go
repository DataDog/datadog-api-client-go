// Create an OpenAI Compliance integration account returns "Created" response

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
	body := datadogV2.OpenAIComplianceIntegrationAccountCreateRequest{
		Data: datadogV2.OpenAIComplianceIntegrationAccountCreateData{
			Attributes: datadogV2.OpenAIComplianceIntegrationAccountCreateAttributes{
				Name: "openai-compliance-acme",
				Authentication: datadogV2.OpenAIComplianceIntegrationAccountAuthenticationRequest{
					OpenAIComplianceIntegrationAccountBearerTokenAuthRequest: &datadogV2.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest{
						AuthType: datadogV2.OPENAICOMPLIANCEINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
						Token:    "your-token",
					}},
				Settings: datadogV2.OpenAIComplianceIntegrationAccountSettingsRequest{
					OpenaiComplianceWorkspaceId: "11111111-aaaa-bbbb-cccc-dddddddddddd",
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
			Type: datadogV2.INTEGRATIONACCOUNTTYPE_INTEGRATION_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateOpenAIComplianceIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOpenAIComplianceIntegrationApi(apiClient)
	resp, r, err := api.CreateOpenAIComplianceIntegrationAccount(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpenAIComplianceIntegrationApi.CreateOpenAIComplianceIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OpenAIComplianceIntegrationApi.CreateOpenAIComplianceIntegrationAccount`:\n%s\n", responseContent)
}
