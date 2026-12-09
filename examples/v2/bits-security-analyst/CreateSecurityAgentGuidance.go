// Create guidance returns "Created" response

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
	body := datadogV2.SecurityAgentGuidanceCreateRequest{
		Data: datadogV2.SecurityAgentGuidanceCreateData{
			Attributes: datadogV2.SecurityAgentGuidanceCreateAttributes{
				Content: "1. Check whether the user has an approved travel ticket. 2. Verify MFA method and device posture.",
				Name:    "Okta impossible travel triage",
				Status:  datadogV2.SECURITYAGENTGUIDANCESTATUS_ENABLED.Ptr(),
				Tags: []string{
					"source:okta",
				},
			},
			Type: datadogV2.SECURITYAGENTGUIDANCETYPE_GUIDANCE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentGuidance", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.CreateSecurityAgentGuidance(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.CreateSecurityAgentGuidance`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.CreateSecurityAgentGuidance`:\n%s\n", responseContent)
}
