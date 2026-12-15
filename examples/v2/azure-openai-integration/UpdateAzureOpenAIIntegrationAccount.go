// Update an Azure OpenAI integration account returns "OK" response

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
	body := datadogV2.AzureOpenAIIntegrationAccountUpdateRequest{
		Data: datadogV2.AzureOpenAIIntegrationAccountUpdateData{
			Attributes: datadogV2.AzureOpenAIIntegrationAccountUpdateAttributes{
				Name: datadog.PtrString("azure-openai-acme"),
				Authentication: &datadogV2.AzureOpenAIIntegrationAccountAuthenticationUpdate{
					AzureOpenAIIntegrationAccountBearerTokenAuthUpdate: &datadogV2.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate{
						AuthType: datadogV2.AZUREOPENAIINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
						Token:    datadog.PtrString("your-token"),
					}},
				Settings: &datadogV2.AzureOpenAIIntegrationAccountSettingsUpdate{
					ResourceId:   datadog.PtrString("my-openai-resource"),
					DeploymentId: datadog.PtrString("gpt-4o-evaluations"),
					ModelVersion: datadog.PtrString("2024-08-01-preview"),
				},
			},
			Id:   "9e2b5d71-3c8a-4f16-b7d4-0a6e1c9f2d58",
			Type: datadogV2.INTEGRATIONACCOUNTTYPE_INTEGRATION_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateAzureOpenAIIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewAzureOpenAIIntegrationApi(apiClient)
	resp, r, err := api.UpdateAzureOpenAIIntegrationAccount(ctx, "account_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AzureOpenAIIntegrationApi.UpdateAzureOpenAIIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `AzureOpenAIIntegrationApi.UpdateAzureOpenAIIntegrationAccount`:\n%s\n", responseContent)
}
