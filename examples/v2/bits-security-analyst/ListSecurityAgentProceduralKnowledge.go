// List procedural knowledge returns "OK" response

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
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentProceduralKnowledge", true)
	configuration.SetUnstableOperationEnabled("v2.ListSecurityAgentProceduralKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.ListSecurityAgentProceduralKnowledge(ctx, *datadogV2.NewListSecurityAgentProceduralKnowledgeOptionalParameters().WithFilterStatus(datadogV2.SECURITYAGENTPROCEDURALKNOWLEDGESTATUS_DISABLED).WithPageSize(50))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.ListSecurityAgentProceduralKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.ListSecurityAgentProceduralKnowledge`:\n%s\n", responseContent)
}
