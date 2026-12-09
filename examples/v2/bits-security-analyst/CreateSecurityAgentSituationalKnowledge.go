// Create situational knowledge returns "Created" response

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
	body := datadogV2.SecurityAgentSituationalKnowledgeCreateRequest{
		Data: datadogV2.SecurityAgentSituationalKnowledgeCreateData{
			Attributes: datadogV2.SecurityAgentSituationalKnowledgeCreateAttributes{
				ApplicableDatasource: *datadog.NewNullableString(datadog.PtrString("aws_cloudtrail")),
				Content:              "Security team is running an authorized scan from 203.0.113.10 through Friday.",
				ExpiresAt:            *datadog.NewNullableTime(datadog.PtrTime(time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC))),
				Status:               datadogV2.SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_ENABLED.Ptr(),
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
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityAgentSituationalKnowledge", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewBitsSecurityAnalystApi(apiClient)
	resp, r, err := api.CreateSecurityAgentSituationalKnowledge(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BitsSecurityAnalystApi.CreateSecurityAgentSituationalKnowledge`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `BitsSecurityAnalystApi.CreateSecurityAgentSituationalKnowledge`:\n%s\n", responseContent)
}
