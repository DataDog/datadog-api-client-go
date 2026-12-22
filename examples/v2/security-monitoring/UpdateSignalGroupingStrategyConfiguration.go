// Update a signal grouping strategy configuration returns "OK" response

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
	body := datadogV2.SignalGroupingStrategyConfigurationUpdateRequest{
		Data: datadogV2.SignalGroupingStrategyConfigurationUpdateData{
			Id:   "repeated_detection",
			Type: datadogV2.SIGNALGROUPINGSTRATEGIESCONFIGURATIONTYPE_SIGNAL_GROUPING_STRATEGIES_CONFIGURATION,
			Attributes: datadogV2.SignalGroupingStrategyConfigurationUpdateAttributes{
				Values: map[string]interface{}{
					"lookback": 86400,
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSignalGroupingStrategyConfiguration", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.UpdateSignalGroupingStrategyConfiguration(ctx, "repeated_detection", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.UpdateSignalGroupingStrategyConfiguration`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.UpdateSignalGroupingStrategyConfiguration`:\n%s\n", responseContent)
}
