// Update Bits Security Analyst settings returns "OK" response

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
	body := datadogV2.SecurityAgentSettingsUpdateRequest{
		Data: datadogV2.SecurityAgentSettingsUpdateData{
			Attributes: datadogV2.SecurityAgentSettingsUpdateAttributes{
				Activated:            datadog.PtrBool(true),
				BenignNoiseThreshold: datadog.PtrInt64(30),
				FilterQuery:          datadog.PtrString("env:prod"),
				GroupingSettings: &datadogV2.SecurityAgentGroupingSettings{
					Strategies: []datadogV2.SecurityAgentGroupingStrategy{
						{
							OnMatch: datadogV2.SecurityAgentGroupingOnMatch{
								Action: datadogV2.SECURITYAGENTGROUPINGACTION_DEDUPE,
							},
							StrategyId: "strat-abc-123",
						},
					},
					Version: datadogV2.SECURITYAGENTGROUPINGSETTINGSVERSION_ONE,
				},
				IsStandalone:   datadog.PtrBool(false),
				MinFilteredPct: datadog.PtrInt32(5),
				MinSeverity:    datadog.PtrInt32(2),
			},
			Type: datadogV2.SECURITYAGENTSETTINGSTYPE_SECURITY_AGENT_SETTINGS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentSettings", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentSettings(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentSettings`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentSettings`:\n%s\n", responseContent)
}
