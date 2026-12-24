// Updating a saved action selects the resource by its path identifier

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
	// there is a valid "saved_action" in the system
	SavedActionDataID := os.Getenv("SAVED_ACTION_DATA_ID")

	body := datadogV2.ActionPlatformUpdateSavedActionRequest{
		Data: datadogV2.ActionPlatformUpdateSavedActionRequestData{
			Id:   datadog.PtrString("00000000-0000-0000-0000-000000000000"),
			Type: "saved_actions",
			Attributes: datadogV2.ActionPlatformUpdateSavedActionRequestAttributes{
				Name: "Updated saved action exampleactionplatform",
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewActionPlatformApi(apiClient)
	resp, r, err := api.UpdateActionPlatformSavedAction(ctx, SavedActionDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionPlatformApi.UpdateActionPlatformSavedAction`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ActionPlatformApi.UpdateActionPlatformSavedAction`:\n%s\n", responseContent)
}
