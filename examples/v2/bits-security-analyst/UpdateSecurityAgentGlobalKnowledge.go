// Update the global knowledge returns "OK" response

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
	body := datadogV2.SecurityAgentGlobalKnowledgeUpdateRequest{
		Data: datadogV2.SecurityAgentGlobalKnowledgeUpdateData{
			Attributes: datadogV2.SecurityAgentGlobalKnowledgeUpdateAttributes{
				Content: "Production runs in AWS us-east-1. The security team is on call in the sec-oncall Slack channel.",
			},
			Type: datadogV2.SECURITYAGENTGLOBALKNOWLEDGETYPE_BITS_AI_ANALYST_GLOBAL_KNOWLEDGE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentGlobalKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentGlobalKnowledge(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentGlobalKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentGlobalKnowledge`:\n%s\n", responseContent)
}
