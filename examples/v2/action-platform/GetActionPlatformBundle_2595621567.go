// Get an action bundle manifest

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
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewActionPlatformApi(apiClient)
	resp, r, err := api.GetActionPlatformBundle(ctx, "com.datadoghq.http", *datadogV2.NewGetActionPlatformBundleOptionalParameters().WithClient("WORKFLOWS"))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionPlatformApi.GetActionPlatformBundle`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ActionPlatformApi.GetActionPlatformBundle`:\n%s\n", responseContent)
}
