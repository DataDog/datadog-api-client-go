// Update a campaign returns "OK" response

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
	body := datadogV2.UpdateCampaignRequest{
		Data: datadogV2.UpdateCampaignRequestData{
			Type: datadogV2.CAMPAIGNTYPE_CAMPAIGN,
			Attributes: datadogV2.UpdateCampaignRequestAttributes{
				Name:        "Q1 Security Campaign",
				Key:         datadog.PtrString("q1-security-2024"),
				Description: datadog.PtrString("Campaign to improve security posture for Q1 2024."),
				Guidance:    datadog.PtrString("Please ensure all services pass the security requirements."),
				OwnerId:     "550e8400-e29b-41d4-a716-446655440000",
				EntityScope: datadog.PtrString("kind:service AND team:platform"),
				PolicyScope: &datadogV2.ScorecardPolicyScope{
					Scopes: []datadogV2.ScorecardPolicyScopeEntry{
						{
							Kind:  "service",
							Query: "team:my-team",
						},
					},
				},
				Priority:  datadogV2.CAMPAIGNPRIORITY_HIGH.Ptr(),
				Status:    "in_progress",
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				DueDate:   datadog.PtrTime(time.Date(2024, 3, 31, 23, 59, 59, 0, time.UTC)),
				RuleIds: []string{
					"q8MQxk8TCqrHnWkx",
					"r9NRyl9UDrsIoXly",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewScorecardsApi(apiClient)
	resp, r, err := api.UpdateScorecardCampaign(ctx, "c10ODp0VCrrIpXmz", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScorecardsApi.UpdateScorecardCampaign`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ScorecardsApi.UpdateScorecardCampaign`:\n%s\n", responseContent)
}
