// Update a situational knowledge entry returns "OK" response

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
	// there is a valid "situational_knowledge" in the system
	SituationalKnowledgeDataID := os.Getenv("SITUATIONAL_KNOWLEDGE_DATA_ID")

	body := datadogV2.SecurityAgentSituationalKnowledgeUpdateRequest{
		Data: datadogV2.SecurityAgentSituationalKnowledgeUpdateData{
			Id:   SituationalKnowledgeDataID,
			Type: datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGETYPE_SITUATIONAL_KNOWLEDGE,
			Attributes: datadogV2.SecurityAgentSituationalKnowledgeUpdateAttributes{
				Title:   datadog.PtrString("Example-Bits-Security-Analyst"),
				Content: "Large S3 reads from role backup-runner between 01:00 and 04:00 UTC are expected. Example-Bits-Security-Analyst",
				Tags: []string{
					"service:backup",
				},
				Status: datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_DISABLED,
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentSituationalKnowledge", true)
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentSituationalKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentSituationalKnowledge(ctx, SituationalKnowledgeDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentSituationalKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentSituationalKnowledge`:\n%s\n", responseContent)
}
