// Send a findings notification preview returns "Successfully sent the notification preview" response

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
	body := datadogV2.PreviewFindingNotificationRuleRequest{
		Data: datadogV2.PreviewFindingNotificationRuleData{
			Attributes: datadogV2.PreviewFindingNotificationRuleAttributes{
				Aggregation: datadogV2.FindingNotificationRuleAggregation{
					Window: 86400000,
				},
				Name: datadog.PtrString("Rule 1"),
				Routing: datadogV2.FindingNotificationRuleRouting{
					FindingNotificationRuleManualRouting: &datadogV2.FindingNotificationRuleManualRouting{
						Mode: datadogV2.FINDINGNOTIFICATIONRULEROUTINGMODE_MANUAL,
						Targets: []string{
							"@slack-test",
						},
					}},
				Rule: datadogV2.FindingNotificationRuleScope{
					FindingTypes: []datadogV2.FindingNotificationRuleFindingType{
						datadogV2.FINDINGNOTIFICATIONRULEFINDINGTYPE_MISCONFIGURATION,
					},
					Query: datadog.PtrString("@severity:critical env:prod"),
				},
			},
			Type: datadogV2.FINDINGNOTIFICATIONRULETYPE_NOTIFICATION_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.SendSecurityFindingsNotificationPreview", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.SendSecurityFindingsNotificationPreview(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.SendSecurityFindingsNotificationPreview`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.SendSecurityFindingsNotificationPreview`:\n%s\n", responseContent)
}
