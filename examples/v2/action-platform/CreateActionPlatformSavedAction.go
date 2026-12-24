// Create a saved action returns "OK" response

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
	body := datadogV2.ActionPlatformCreateSavedActionRequest{
		Data: datadogV2.ActionPlatformCreateSavedActionRequestData{
			Attributes: datadogV2.ActionPlatformCreateSavedActionRequestAttributes{
				ActionDisplayName: "HTTP request",
				ActionFqn:         "com.datadoghq.http.request",
				Description:       datadog.PtrString("example"),
				Name:              "HTTP request",
				SnippetData: datadogV2.ActionPlatformSavedActionRequestSnippet{
					ActionInputs: []datadogV2.ActionPlatformSavedActionInput{
						{
							Name: datadog.PtrString("url"),
						},
					},
					ConnectionId: datadog.PtrString("example"),
				},
				Visibility: datadogV2.ACTIONPLATFORMSAVEDACTIONATTRIBUTESVISIBILITY_USER,
			},
			Type: "snippets",
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewActionPlatformApi(apiClient)
	resp, r, err := api.CreateActionPlatformSavedAction(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionPlatformApi.CreateActionPlatformSavedAction`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ActionPlatformApi.CreateActionPlatformSavedAction`:\n%s\n", responseContent)
}
