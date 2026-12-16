// Replace a configuration policy returns "OK" response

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
	// there is a valid "fleet_config_policy" in the system
	FleetConfigPolicyID := os.Getenv("FLEET_CONFIG_POLICY_ID")

	body := datadogV2.FleetConfigPolicyV2UpdateRequest{
		Data: datadogV2.FleetConfigPolicyV2UpdateData{
			Attributes: datadogV2.FleetConfigPolicyV2UpdateAttributes{
				ConfigOperations: `[{"file_op":"merge-patch","file_path":"/datadog.yaml","patch":{"tags":["env:prod","updated:true"]}}]`,
				Description:      datadog.PtrString("Updated configuration policy"),
				Name:             "Updated Example-Fleet-Automation policy",
				Query:            datadog.PtrString("env:prod AND service:example-fleet-automation"),
				Status:           datadogV2.FLEETCONFIGPOLICYV2STATUS_INACTIVE.Ptr(),
				Tags: *datadog.NewNullableList(&[]string{
					"team:fleet",
					"updated:true",
				}),
				Version: datadog.PtrInt64(1),
			},
			Id:   datadog.PtrString(FleetConfigPolicyID),
			Type: datadogV2.FLEETCONFIGPOLICYV2RESOURCETYPE_CONFIG_POLICY,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateFleetConfigPolicyV2", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewFleetAutomationApi(apiClient)
	resp, r, err := api.UpdateFleetConfigPolicyV2(ctx, FleetConfigPolicyID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FleetAutomationApi.UpdateFleetConfigPolicyV2`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `FleetAutomationApi.UpdateFleetConfigPolicyV2`:\n%s\n", responseContent)
}
