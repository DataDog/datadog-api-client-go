// Create a case with insights returns "CREATED" response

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
	body := datadogV2.CaseCreateRequest{
		Data: datadogV2.CaseCreate{
			Attributes: datadogV2.CaseCreateAttributes{
				Priority: datadogV2.CASEPRIORITY_NOT_DEFINED.Ptr(),
				Title:    "Case with insights in 0cfbc5cbc676ee71",
				TypeId:   "00000000-0000-0000-0000-000000000001",
				Insights: []datadogV2.CaseInsight{
					{
						Type:       datadogV2.CASEINSIGHTTYPE_SECURITY_SIGNAL,
						Ref:        "/security/signals?event=AQAAAYvzExampleSignalId",
						ResourceId: "AQAAAYvzExampleSignalId",
					},
					{
						Type:       datadogV2.CASEINSIGHTTYPE_ERROR_TRACKING,
						Ref:        "/error-tracking/issue/2841440d-e780-4fe2-96cd-6a8c1d194da5",
						ResourceId: "2841440d-e780-4fe2-96cd-6a8c1d194da5",
					},
				},
			},
			Relationships: &datadogV2.CaseCreateRelationships{
				Project: datadogV2.ProjectRelationship{
					Data: datadogV2.ProjectRelationshipData{
						Id:   "d4bbe1af-f36e-42f1-87c1-493ca35c320e",
						Type: datadogV2.PROJECTRESOURCETYPE_PROJECT,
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
	resp, r, err := api.CreateCase(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementApi.CreateCase`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementApi.CreateCase`:\n%s\n", responseContent)
}
