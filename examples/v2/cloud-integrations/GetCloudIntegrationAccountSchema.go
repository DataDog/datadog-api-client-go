// Get a cloud integration account schema returns "OK" response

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
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.GetCloudIntegrationAccountSchema", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudIntegrationsApi(apiClient)
	resp, r, err := api.GetCloudIntegrationAccountSchema(ctx, "integration")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudIntegrationsApi.GetCloudIntegrationAccountSchema`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudIntegrationsApi.GetCloudIntegrationAccountSchema`:\n%s\n", responseContent)
}
