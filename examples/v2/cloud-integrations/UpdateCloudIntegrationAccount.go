// Update a cloud integration account returns "OK" response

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
	body := datadogV2.CloudIntegrationAccountUpdateRequest{
		Data: datadogV2.CloudIntegrationAccountUpdateData{
			Attributes: &datadogV2.CloudIntegrationAccountUpdateAttributes{
				Name: datadog.PtrString("nebius-prod-renamed"),
				Settings: map[string]interface{}{
					"region": "us-1",
				},
				Secrets: map[string]interface{}{
					"access_token": "my-access-token",
				},
			},
			Id:   datadog.PtrString("1af25599-a5ca-4885-9aca-f4b7ee3f7e01"),
			Type: datadogV2.CLOUDINTEGRATIONACCOUNTTYPE_ACCOUNT,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateCloudIntegrationAccount", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudIntegrationsApi(apiClient)
	resp, r, err := api.UpdateCloudIntegrationAccount(ctx, "integration", "account_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudIntegrationsApi.UpdateCloudIntegrationAccount`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudIntegrationsApi.UpdateCloudIntegrationAccount`:\n%s\n", responseContent)
}
