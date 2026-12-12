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
	// there is a valid "procedural_knowledge" in the system
	ProceduralKnowledgeDataAttributesName := os.Getenv("PROCEDURAL_KNOWLEDGE_DATA_ATTRIBUTES_NAME")
	ProceduralKnowledgeDataID := os.Getenv("PROCEDURAL_KNOWLEDGE_DATA_ID")

	body := datadogV2.SecurityAgentProceduralKnowledgeUpdateRequest{
		Data: datadogV2.SecurityAgentProceduralKnowledgeUpdateData{
			Id:   ProceduralKnowledgeDataID,
			Type: datadogV2.SECURITYAGENTPROCEDURALKNOWLEDGETYPE_PROCEDURAL_KNOWLEDGE,
			Attributes: datadogV2.SecurityAgentProceduralKnowledgeUpdateAttributes{
				Name: ProceduralKnowledgeDataAttributesName,
				Content: `1. Check the user's recent VPN logins.
2. Check the device posture.
3. Ask the user to confirm the login. Example-Bits-Security-Analyst`,
				Tags: []string{
					"source:okta",
				},
				Status: datadogV2.SECURITYAGENTPROCEDURALKNOWLEDGESTATUS_DISABLED,
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentProceduralKnowledge", true)
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentProceduralKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentProceduralKnowledge(ctx, ProceduralKnowledgeDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentProceduralKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentProceduralKnowledge`:\n%s\n", responseContent)
}
