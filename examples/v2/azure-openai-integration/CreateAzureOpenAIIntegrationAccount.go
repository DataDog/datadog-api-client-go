// Create an Azure OpenAI integration account returns "Created" response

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
	body := datadogV2.AzureOpenAIIntegrationAccountCreateRequest{
		Data: datadogV2.AzureOpenAIIntegrationAccountCreateData{
			Attributes: datadogV2.AzureOpenAIIntegrationAccountCreateAttributes{
				Name: "azure-openai-acme",
				Authentication: datadogV2.AzureOpenAIIntegrationAccountAuthenticationRequest{
					AzureOpenAIIntegrationAccountBearerTokenAuthRequest: &datadogV2.AzureOpenAIIntegrationAccountBearerTokenAuthRequest{
						AuthType: datadogV2.AZUREOPENAIINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
						Token:    "your-token",
					}},
				Settings: datadogV2.AzureOpenAIIntegrationAccountSettingsRequest{
					ResourceId:   "my-openai-resource",
					DeploymentId: "gpt-4o-evaluations",
					ModelVersion: "2024-08-01-preview",
				},
			},
			Type: datadogV2.INTEGRATIONACCOUNTTYPE_INTEGRATION_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateAzureOpenAIIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewAzureOpenAIIntegrationApi(apiClient)
	resp, r, err := api.CreateAzureOpenAIIntegrationAccount(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AzureOpenAIIntegrationApi.CreateAzureOpenAIIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `AzureOpenAIIntegrationApi.CreateAzureOpenAIIntegrationAccount`:\n%s\n", responseContent)
}
