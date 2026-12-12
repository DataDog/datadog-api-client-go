// Delete a procedural knowledge entry returns "No Content" response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	// there is a valid "procedural_knowledge" in the system
	ProceduralKnowledgeDataID := os.Getenv("PROCEDURAL_KNOWLEDGE_DATA_ID")

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentProceduralKnowledge", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteSecurityAgentProceduralKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	r, err := api.DeleteSecurityAgentProceduralKnowledge(ctx, ProceduralKnowledgeDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.DeleteSecurityAgentProceduralKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
