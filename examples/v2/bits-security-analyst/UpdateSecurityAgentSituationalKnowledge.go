// Update situational knowledge returns "OK" response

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
	body := datadogV2.SecurityAgentSituationalKnowledgeUpdateRequest{
		Data: datadogV2.SecurityAgentSituationalKnowledgeUpdateData{
			Attributes: datadogV2.SecurityAgentSituationalKnowledgeUpdateAttributes{
				ApplicableDatasource: *datadog.NewNullableString(datadog.PtrString("aws_cloudtrail")),
				Content:              datadog.PtrString("Security team is running an authorized scan from 203.0.113.10 through next Monday."),
				ExpectedVersion:      datadog.PtrInt64(1),
				ExpiresAt:            *datadog.NewNullableTime(datadog.PtrTime(time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC))),
				Status:               datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED.Ptr(),
				Tags: []string{
					"source:cloudtrail",
				},
				Title: datadog.PtrString("Planned penetration test"),
			},
			Type: datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGETYPE_SITUATIONAL_KNOWLEDGE,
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
