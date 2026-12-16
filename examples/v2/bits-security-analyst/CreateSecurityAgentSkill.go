// Create a skill returns "Created" response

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
	body := datadogV2.SecurityAgentSkillCreateRequest{
		Data: datadogV2.SecurityAgentSkillCreateData{
			Type: datadogV2.SECURITYAGENTSKILLTYPE_SKILLS,
			Attributes: datadogV2.SecurityAgentSkillCreateAttributes{
				Name: "Example-Bits-Security-Analyst",
				Content: `1. Check the user's recent VPN logins.
2. Ask the user to confirm the login. Example-Bits-Security-Analyst`,
				Tags: []string{
					"source:okta",
				},
				Status: datadogV2.SECURITYAGENTSKILLSTATUS_DISABLED,
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentSkill", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.CreateSecurityAgentSkill(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.CreateSecurityAgentSkill`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.CreateSecurityAgentSkill`:\n%s\n", responseContent)
}
