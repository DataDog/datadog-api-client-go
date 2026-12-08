// Remove insights from a case returns "OK" response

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
	body := datadogV2.CaseInsightsRequest{
		Data: datadogV2.CaseInsightsData{
			Attributes: datadogV2.CaseInsightsAttributes{
				Insights: []datadogV2.CaseInsight{
					{
						Ref:        "/security/signals?event=AQAAAYvzExampleSignalId",
						ResourceId: "AQAAAYvzExampleSignalId",
						Type:       datadogV2.CASEINSIGHTTYPE_SECURITY_SIGNAL,
					},
				},
			},
			Type: datadogV2.CASERESOURCETYPE_CASE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCaseManagementApi(apiClient)
	resp, r, err := api.RemoveCaseInsights(ctx, "case_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementApi.RemoveCaseInsights`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementApi.RemoveCaseInsights`:\n%s\n", responseContent)
}
