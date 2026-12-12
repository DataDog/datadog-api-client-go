// Delete a situational knowledge entry returns "No Content" response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	// there is a valid "situational_knowledge" in the system
	SituationalKnowledgeDataID := os.Getenv("SITUATIONAL_KNOWLEDGE_DATA_ID")

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentSituationalKnowledge", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteSecurityAgentSituationalKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	r, err := api.DeleteSecurityAgentSituationalKnowledge(ctx, SituationalKnowledgeDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.DeleteSecurityAgentSituationalKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
