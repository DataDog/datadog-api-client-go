// Record a rule's hygiene action returns "Created" response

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
	body := datadogV2.SecurityMonitoringRuleHygieneActionRequest{
		Data: datadogV2.SecurityMonitoringRuleHygieneActionRequestData{
			Attributes: datadogV2.SecurityMonitoringRuleHygieneActionRequestAttributes{
				Action: datadogV2.SECURITYMONITORINGRULEHYGIENEACTIONTYPE_NO_ACTION,
				Note:   datadog.PtrString("Cleared by the API spec test suite."),
			},
			Type: datadogV2.SECURITYMONITORINGRULEHYGIENEACTIONRESOURCETYPE_RULE_HYGIENE_ACTION,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.RecordSecurityMonitoringRuleHygieneAction(ctx, "def-000-ijp", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.RecordSecurityMonitoringRuleHygieneAction`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.RecordSecurityMonitoringRuleHygieneAction`:\n%s\n", responseContent)
}
