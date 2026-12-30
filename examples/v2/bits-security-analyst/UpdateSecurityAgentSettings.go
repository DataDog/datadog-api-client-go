// Update the Bits Security Analyst settings returns "OK" response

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
	body := datadogV2.SecurityAgentSettingsUpdateRequest{
		Data: datadogV2.SecurityAgentSettingsUpdateData{
			Type: datadogV2.SECURITYAGENTSETTINGSTYPE_SETTINGS,
			Attributes: datadogV2.SecurityAgentSettingsUpdateAttributes{
				MinimumSeverity: datadogV2.SECURITYAGENTMINIMUMSEVERITY_MEDIUM.Ptr(),
				QueryFilter:     datadog.PtrString("source:cloudtrail"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentSettings(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentSettings`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentSettings`:\n%s\n", responseContent)
}
