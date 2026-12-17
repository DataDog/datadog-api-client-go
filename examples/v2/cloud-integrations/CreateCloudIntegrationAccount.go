// Create a cloud integration account returns "Created" response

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
	body := datadogV2.CloudIntegrationAccountCreateRequest{
		Data: datadogV2.CloudIntegrationAccountCreateData{
			Attributes: datadogV2.CloudIntegrationAccountCreateAttributes{
				Name: "nebius-prod",
				Settings: map[string]interface{}{
					"region": "us-1",
				},
				Secrets: map[string]interface{}{
					"access_token": "my-access-token",
				},
			},
			Type: datadogV2.CLOUDINTEGRATIONACCOUNTTYPE_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateCloudIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudIntegrationsApi(apiClient)
	resp, r, err := api.CreateCloudIntegrationAccount(ctx, "integration", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudIntegrationsApi.CreateCloudIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudIntegrationsApi.CreateCloudIntegrationAccount`:\n%s\n", responseContent)
}
