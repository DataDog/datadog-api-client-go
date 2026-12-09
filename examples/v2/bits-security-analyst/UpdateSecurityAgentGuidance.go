// Update guidance returns "OK" response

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
	body := datadogV2.SecurityAgentGuidanceUpdateRequest{
		Data: datadogV2.SecurityAgentGuidanceUpdateData{
			Attributes: datadogV2.SecurityAgentGuidanceUpdateAttributes{
				Content:         datadog.PtrString("1. Check approved travel tickets. 2. Verify MFA method and device posture."),
				ExpectedVersion: datadog.PtrInt64(1),
				Name:            datadog.PtrString("Okta impossible travel triage"),
				Status:          datadogV2.SECURITYAGENTGUIDANCESTATUS_ENABLED.Ptr(),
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
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentGuidance", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentGuidance(ctx, "guidance_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentGuidance`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentGuidance`:\n%s\n", responseContent)
}
