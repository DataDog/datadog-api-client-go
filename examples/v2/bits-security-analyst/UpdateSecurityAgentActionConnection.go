// Set an action connection binding returns "OK" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	body := datadogV2.SecurityAgentActionConnectionUpdateRequest{
		Data: datadogV2.SecurityAgentActionConnectionUpdateData{
			Attributes: datadogV2.SecurityAgentActionConnectionUpdateAttributes{
				ConnectionId: uuid.MustParse("3f2504e0-4f89-11d3-9a0c-0305e82c3301"),
			},
			Type: datadogV2.SECURITYAGENTACTIONCONNECTIONTYPE_ACTION_CONNECTION_BINDING,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentActionConnection", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentActionConnection(ctx, "urlscan", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentActionConnection`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentActionConnection`:\n%s\n", responseContent)
}
