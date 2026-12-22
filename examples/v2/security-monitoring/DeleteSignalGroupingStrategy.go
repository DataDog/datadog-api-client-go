// Delete a user-defined signal grouping strategy returns "No Content" response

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
	// there is a valid "signal_grouping_strategy" in the system
	SignalGroupingStrategyDataAttributesVersion, _ := strconv.ParseInt(os.Getenv("SIGNAL_GROUPING_STRATEGY_DATA_ATTRIBUTES_VERSION"), 10, 64)
	SignalGroupingStrategyDataID := os.Getenv("SIGNAL_GROUPING_STRATEGY_DATA_ID")

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.DeleteSignalGroupingStrategy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	r, err := api.DeleteSignalGroupingStrategy(ctx, SignalGroupingStrategyDataID, SignalGroupingStrategyDataAttributesVersion)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.DeleteSignalGroupingStrategy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
