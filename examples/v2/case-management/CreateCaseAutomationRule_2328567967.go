// Create an automation rule with integration template routing returns "Created" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	body := datadogV2.AutomationRuleCreateRequest{
		Data: datadogV2.AutomationRuleCreate{
			Attributes: datadogV2.AutomationRuleCreateAttributes{
				Action: datadogV2.AutomationRuleAction{
					Data: datadogV2.AutomationRuleActionData{
						TemplateId: datadog.PtrUUID(uuid.MustParse("8c6a4d6e-3f2b-4c1a-9e7d-2b5f0a1c9d84")),
					},
					Type: datadogV2.AUTOMATIONRULEACTIONTYPE_ROUTE_TO_INTEGRATION,
				},
				Name:  "Route critical work items to Jira",
				Query: datadog.PtrString("priority:P1"),
				State: datadogV2.CASEAUTOMATIONRULESTATE_ENABLED.Ptr(),
				Trigger: datadogV2.AutomationRuleTrigger{
					Data: &datadogV2.AutomationRuleTriggerData{},
					Type: datadogV2.AUTOMATIONRULETRIGGERTYPE_CASE_UPDATED,
				},
			},
			Type: datadogV2.CASEAUTOMATIONRULERESOURCETYPE_RULE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCaseManagementApi(apiClient)
	resp, r, err := api.CreateCaseAutomationRule(ctx, "project_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementApi.CreateCaseAutomationRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementApi.CreateCaseAutomationRule`:\n%s\n", responseContent)
}
