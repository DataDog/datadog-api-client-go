// Create a findings notification rule with dynamic routing returns "Successfully created the notification rule" response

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
	body := datadogV2.CreateFindingNotificationRuleRequest{
		Data: datadogV2.CreateFindingNotificationRuleData{
			Attributes: datadogV2.CreateFindingNotificationRuleAttributes{
				Aggregation: datadogV2.FindingNotificationRuleAggregation{
					Window: 0,
				},
				Enabled: datadog.PtrBool(true),
				Name:    "Example-Security-Monitoring",
				Routing: datadogV2.FindingNotificationRuleRouting{
					FindingNotificationRuleDynamicRouting: &datadogV2.FindingNotificationRuleDynamicRouting{
						Fallback: "@slack-fallback",
						Mode:     datadogV2.FINDINGNOTIFICATIONRULEROUTINGMODE_DYNAMIC,
					}},
				Rule: datadogV2.FindingNotificationRuleScope{
					FindingTypes: []datadogV2.FindingNotificationRuleFindingType{
						datadogV2.FINDINGNOTIFICATIONRULEFINDINGTYPE_STATIC_CODE_VULNERABILITY,
					},
					Query: datadog.PtrString("@risk.has_exploit_available:true @severity:critical"),
				},
			},
			Type: datadogV2.FINDINGNOTIFICATIONRULETYPE_NOTIFICATION_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityFindingsNotificationRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.CreateSecurityFindingsNotificationRule(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.CreateSecurityFindingsNotificationRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.CreateSecurityFindingsNotificationRule`:\n%s\n", responseContent)
}
