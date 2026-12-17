// Get the health of a batch of rules returns "OK" response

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
	// there is a valid "rule_health" in the system
	RuleHealthAttributesRuleid := os.Getenv("RULE_HEALTH_ATTRIBUTES_RULEID")

	body := datadogV2.SecurityMonitoringRuleHealthBatchGetRequest{
		Data: datadogV2.SecurityMonitoringRuleHealthBatchGetRequestData{
			Attributes: datadogV2.SecurityMonitoringRuleHealthBatchGetRequestAttributes{
				RuleIds: []string{
					RuleHealthAttributesRuleid,
				},
			},
			Type: datadogV2.SECURITYMONITORINGRULEHEALTHBATCHGETREQUESTTYPE_BATCH_GET_RULE_HEALTH_REQUEST,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.BatchGetSecurityMonitoringRuleHealth(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.BatchGetSecurityMonitoringRuleHealth`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.BatchGetSecurityMonitoringRuleHealth`:\n%s\n", responseContent)
}
