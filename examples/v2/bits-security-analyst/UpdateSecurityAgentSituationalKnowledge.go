// Update a situational knowledge entry returns "OK" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	body := datadogV2.SecurityAgentSituationalKnowledgeRequest{
		Data: datadogV2.SecurityAgentSituationalKnowledgeRequestData{
			Attributes: datadogV2.SecurityAgentSituationalKnowledgeRequestAttributes{
				ApplicableDatasource: datadog.PtrString("cloudtrail"),
				Approve:              datadog.PtrBool(false),
				Content:              "The backup-runner service account logs in from 10.0.0.0/8 every night at 02:00 UTC.",
				ExpectedVersion:      datadog.PtrInt64(2),
				ExpirationTime:       datadog.PtrTime(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
				KnowledgeSourceId:    datadog.PtrString("run-42"),
				Status:               datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_ENABLED,
				Tags: []string{
					"service:backup-runner",
				},
				Title: datadog.PtrString("Nightly backup job"),
			},
			Type: datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGETYPE_BITS_AI_ANALYST_SITUATIONAL_KNOWLEDGE,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityAgentSituationalKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.UpdateSecurityAgentSituationalKnowledge(ctx, "knowledge_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.UpdateSecurityAgentSituationalKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.UpdateSecurityAgentSituationalKnowledge`:\n%s\n", responseContent)
}
