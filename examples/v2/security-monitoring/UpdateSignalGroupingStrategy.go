// Update a user-defined signal grouping strategy returns "OK" response

package main

import (
	"context"
	"encoding/json"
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

	body := datadogV2.SignalGroupingStrategyUpdateRequest{
		Data: datadogV2.SignalGroupingStrategyUpdateData{
			Attributes: datadogV2.SignalGroupingStrategyUpdateAttributes{
				Description: datadog.PtrString("Groups security signals about the same user."),
				Name:        datadog.PtrString("Example-Security-Monitoring"),
				Spec: &datadogV2.SignalGroupingStrategySpec{
					Condition: "user",
					KeyParts: []datadogV2.SignalGroupingStrategySpecKeyPart{
						{
							Name: "user",
							SourceAttributes: []string{
								"@usr.id",
							},
						},
					},
					Related: datadogV2.SignalGroupingRelatedSignals{
						Lookback: datadog.PtrInt64(86400),
						Query:    "*",
					},
					Triggering: datadogV2.SignalGroupingSignalSelection{
						Query: "@workflow.rule.type:log_detection",
					},
				},
				StrategyType: datadogV2.SIGNALGROUPINGUSERDEFINEDSTRATEGYTYPE_USER_DEFINED.Ptr(),
				Version:      SignalGroupingStrategyDataAttributesVersion,
			},
			Id:   SignalGroupingStrategyDataID,
			Type: datadogV2.SIGNALGROUPINGSTRATEGIESTYPE_SIGNAL_GROUPING_STRATEGIES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSignalGroupingStrategy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.UpdateSignalGroupingStrategy(ctx, SignalGroupingStrategyDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.UpdateSignalGroupingStrategy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.UpdateSignalGroupingStrategy`:\n%s\n", responseContent)
}
