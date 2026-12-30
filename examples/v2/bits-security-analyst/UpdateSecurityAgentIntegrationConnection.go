// Set an integration connection returns "OK" response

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
	// there is a valid "action_connection" in the system
	ActionConnectionDataID := os.Getenv("ACTION_CONNECTION_DATA_ID")

	body := datadogV2.SecurityAgentIntegrationConnectionUpdateRequest{
		Data: datadogV2.SecurityAgentIntegrationConnectionData{
			Id:   "aws",
			Type: datadogV2.SECURITYAGENTINTEGRATIONCONNECTIONTYPE_INTEGRATION_CONNECTIONS,
			Attributes: datadogV2.SecurityAgentIntegrationConnectionAttributes{
				ConnectionId: ActionConnectionDataID,
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentIntegrationConnection(ctx, "aws", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentIntegrationConnection`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentIntegrationConnection`:\n%s\n", responseContent)
}
