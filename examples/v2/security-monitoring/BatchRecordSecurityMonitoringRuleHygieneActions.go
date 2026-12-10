// Record hygiene actions for a batch of rules returns "Created" response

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
	body := datadogV2.SecurityMonitoringRuleHygieneActionBatchRequest{
		Data: datadogV2.SecurityMonitoringRuleHygieneActionBatchRequestData{
			Attributes: datadogV2.SecurityMonitoringRuleHygieneActionBatchRequestAttributes{
				Actions: []datadogV2.SecurityMonitoringRuleHygieneActionBatchItem{
					{
						Action: datadogV2.SECURITYMONITORINGRULEHYGIENEACTIONTYPE_NO_ACTION,
						Note:   datadog.PtrString("Cleared by the API spec test suite."),
						RuleId: "def-000-ijp",
					},
				},
			},
			Type: datadogV2.SECURITYMONITORINGRULEHYGIENEACTIONBATCHREQUESTTYPE_BATCH_RULE_HYGIENE_ACTION_REQUEST,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.BatchRecordSecurityMonitoringRuleHygieneActions(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.BatchRecordSecurityMonitoringRuleHygieneActions`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.BatchRecordSecurityMonitoringRuleHygieneActions`:\n%s\n", responseContent)
}
