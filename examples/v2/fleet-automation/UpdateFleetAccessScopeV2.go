// Update an access scope returns "OK" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	// there is a valid "fleet_access_scope" in the system
	FleetAccessScopeID := uuid.MustParse(os.Getenv("FLEET_ACCESS_SCOPE_ID"))

	body := datadogV2.FleetAccessScopeUpdateRequest{
		Data: datadogV2.FleetAccessScopeUpdateData{
			Attributes: datadogV2.FleetAccessScopeUpdateAttributes{
				Features: &datadogV2.FleetAccessScopeFeatures{
					Configure: datadog.PtrBool(true),
				},
			},
			Type: datadogV2.FLEETACCESSSCOPETYPE_ACCESS_SCOPE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateFleetAccessScopeV2", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewFleetAutomationApi(apiClient)
	resp, r, err := api.UpdateFleetAccessScopeV2(ctx, FleetAccessScopeID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FleetAutomationApi.UpdateFleetAccessScopeV2`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `FleetAutomationApi.UpdateFleetAccessScopeV2`:\n%s\n", responseContent)
}
