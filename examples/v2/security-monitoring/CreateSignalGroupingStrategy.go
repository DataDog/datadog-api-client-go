// Create a user-defined signal grouping strategy returns "Created" response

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
	body := datadogV2.SignalGroupingStrategyCreateRequest{
		Data: datadogV2.SignalGroupingStrategyCreateData{
			Attributes: datadogV2.SignalGroupingStrategyCreateAttributes{
				Description: datadog.PtrString("Groups security signals about the same user."),
				Name:        "Example-Security-Monitoring",
				Spec: datadogV2.SignalGroupingStrategySpec{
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
			},
			Type: datadogV2.SIGNALGROUPINGSTRATEGIESTYPE_SIGNAL_GROUPING_STRATEGIES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSignalGroupingStrategy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.CreateSignalGroupingStrategy(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.CreateSignalGroupingStrategy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.CreateSignalGroupingStrategy`:\n%s\n", responseContent)
}
