// Create a situational knowledge entry returns "Created" response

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
	body := datadogV2.SecurityAgentSituationalKnowledgeCreateRequest{
		Data: datadogV2.SecurityAgentSituationalKnowledgeCreateData{
			Type: datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGETYPE_SITUATIONAL_KNOWLEDGE,
			Attributes: datadogV2.SecurityAgentSituationalKnowledgeCreateAttributes{
				Title:   datadog.PtrString("Example-Bits-Security-Analyst"),
				Content: "Large S3 reads from role backup-runner between 01:00 and 03:00 UTC are expected. Example-Bits-Security-Analyst",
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
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.CreateSecurityAgentSituationalKnowledge(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.CreateSecurityAgentSituationalKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.CreateSecurityAgentSituationalKnowledge`:\n%s\n", responseContent)
}
