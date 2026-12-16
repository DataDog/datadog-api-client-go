// Create a configuration policy returns "Created" response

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
	body := datadogV2.FleetConfigPolicyV2CreateRequest{
		Data: datadogV2.FleetConfigPolicyV2CreateData{
			Attributes: datadogV2.FleetConfigPolicyV2CreateAttributes{
				ConfigOperations: `[{"file_op":"merge-patch","file_path":"/datadog.yaml","patch":{"tags":["env:prod"]}}]`,
				Description:      datadog.PtrString("Configuration policy created by BDD test"),
				Name:             "Test Example-Fleet-Automation policy",
				Query:            datadog.PtrString("env:prod AND service:example-fleet-automation"),
				Status:           datadogV2.FLEETCONFIGPOLICYV2STATUS_INACTIVE.Ptr(),
				Tags: *datadog.NewNullableList(&[]string{
					"team:fleet",
				}),
			},
			Type: datadogV2.FLEETCONFIGPOLICYV2RESOURCETYPE_CONFIG_POLICY,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateFleetConfigPolicyV2", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewFleetAutomationApi(apiClient)
	resp, r, err := api.CreateFleetConfigPolicyV2(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FleetAutomationApi.CreateFleetConfigPolicyV2`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `FleetAutomationApi.CreateFleetConfigPolicyV2`:\n%s\n", responseContent)
}
