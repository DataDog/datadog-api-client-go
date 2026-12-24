// Delete a saved action returns "No Content" response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	// there is a valid "saved_action" in the system
	SavedActionDataID := os.Getenv("SAVED_ACTION_DATA_ID")

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewActionPlatformApi(apiClient)
	r, err := api.DeleteActionPlatformSavedAction(ctx, SavedActionDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionPlatformApi.DeleteActionPlatformSavedAction`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
