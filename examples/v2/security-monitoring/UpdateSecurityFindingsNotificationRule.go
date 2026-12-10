// Update a findings notification rule returns "Successfully updated the notification rule" response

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
	// there is a valid "valid_finding_notification_rule" in the system
	ValidFindingNotificationRuleDataID := os.Getenv("VALID_FINDING_NOTIFICATION_RULE_DATA_ID")

	body := datadogV2.UpdateFindingNotificationRuleRequest{
		Data: datadogV2.UpdateFindingNotificationRuleData{
			Attributes: datadogV2.UpdateFindingNotificationRuleAttributes{
				Aggregation: datadogV2.FindingNotificationRuleAggregation{
					Window: 0,
				},
				Enabled: false,
				Name:    "Example-Security-Monitoring",
				Routing: datadogV2.FindingNotificationRuleRouting{
					FindingNotificationRuleManualRouting: &datadogV2.FindingNotificationRuleManualRouting{
						Mode: datadogV2.FINDINGNOTIFICATIONRULEROUTINGMODE_MANUAL,
						Targets: []string{
							"@email@email.com",
						},
					}},
				Rule: datadogV2.FindingNotificationRuleScope{
					FindingTypes: []datadogV2.FindingNotificationRuleFindingType{
						datadogV2.FINDINGNOTIFICATIONRULEFINDINGTYPE_MISCONFIGURATION,
					},
					Query: datadog.PtrString("env:staging"),
				},
			},
			Id:   ValidFindingNotificationRuleDataID,
			Type: datadogV2.FINDINGNOTIFICATIONRULETYPE_NOTIFICATION_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityFindingsNotificationRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.UpdateSecurityFindingsNotificationRule(ctx, ValidFindingNotificationRuleDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.UpdateSecurityFindingsNotificationRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.UpdateSecurityFindingsNotificationRule`:\n%s\n", responseContent)
}
