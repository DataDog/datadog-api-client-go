// Bulk update detection rule activations returns "OK" response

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
	body := datadogV2.SecurityAgentRuleActivationsBulkUpdateRequest{
		Data: datadogV2.SecurityAgentRuleActivationsBulkUpdateData{
			Attributes: datadogV2.SecurityAgentRuleActivationsBulkUpdateAttributes{
				Rules: []datadogV2.SecurityAgentRuleActivationBulkItem{
					{
						Enabled: true,
						RuleId:  "abc-def-ghi",
					},
				},
			},
			Type: datadogV2.SECURITYAGENTRULEACTIVATIONSBULKUPDATETYPE_RULE_ACTIVATIONS_BULK_UPDATE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentRuleActivations", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentRuleActivations(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentRuleActivations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentRuleActivations`:\n%s\n", responseContent)
}
