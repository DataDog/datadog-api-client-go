// Resume a Bits AI investigation returns "OK" response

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
	body := datadogV2.ResumeInvestigationRequest{
		Data: datadogV2.ResumeInvestigationRequestData{
			Attributes: datadogV2.ResumeInvestigationRequestDataAttributes{
				Message: "Check the deployment timeline.",
			},
			Type: datadogV2.RESUMEINVESTIGATIONREQUESTTYPE_RESUME_INVESTIGATION_REQUEST,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.ResumeInvestigation", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsAIApi(apiClient)
	resp, r, err := api.ResumeInvestigation(ctx, "id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsAIApi.ResumeInvestigation`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsAIApi.ResumeInvestigation`:\n%s\n", responseContent)
}
