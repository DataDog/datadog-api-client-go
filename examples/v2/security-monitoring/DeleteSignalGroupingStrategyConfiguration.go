// Reset a signal grouping strategy configuration returns "No Content" response

package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	// there is a valid "signal_grouping_strategy_configuration" in the system
	SignalGroupingStrategyConfigurationDataAttributesVersion, _ := strconv.ParseInt(os.Getenv("SIGNAL_GROUPING_STRATEGY_CONFIGURATION_DATA_ATTRIBUTES_VERSION"), 10, 64)

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.DeleteSignalGroupingStrategyConfiguration", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	r, err := api.DeleteSignalGroupingStrategyConfiguration(ctx, "repeated_detection", SignalGroupingStrategyConfigurationDataAttributesVersion)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.DeleteSignalGroupingStrategyConfiguration`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
