// Update a procedural knowledge entry returns "OK" response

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
	body := datadogV2.SecurityAgentProceduralKnowledgeRequest{
		Data: datadogV2.SecurityAgentProceduralKnowledgeRequestData{
			Attributes: datadogV2.SecurityAgentProceduralKnowledgeRequestAttributes{
				Content: `1. Check the user's recent VPN logins.
2. Ask the user to confirm the login.`,
				Name:   "Triage impossible travel",
				Status: datadogV2.SECURITYAGENTPROCEDURALKNOWLEDGESTATUS_ENABLED.Ptr(),
				Tags: []string{
					"source:okta",
				},
			},
			Type: datadogV2.SECURITYAGENTPROCEDURALKNOWLEDGETYPE_BITS_AI_ANALYST_PROCEDURAL_KNOWLEDGE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentProceduralKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentProceduralKnowledge(ctx, "knowledge_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentProceduralKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentProceduralKnowledge`:\n%s\n", responseContent)
}
