// Create a new campaign returns "Created" response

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
	// there is a valid "create_scorecard_rule" in the system
	CreateScorecardRuleDataID := os.Getenv("CREATE_SCORECARD_RULE_DATA_ID")

	body := datadogV2.CreateCampaignRequest{
		Data: datadogV2.CreateCampaignRequestData{
			Attributes: datadogV2.CreateCampaignRequestAttributes{
				Name:      "Example-Scorecard",
				Key:       "examplescorecard",
				OwnerId:   "550e8400-e29b-41d4-a716-446655440000",
				StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				Priority:  datadogV2.CAMPAIGNPRIORITY_HIGH.Ptr(),
				PolicyScope: &datadogV2.ScorecardPolicyScope{
					Scopes: []datadogV2.ScorecardPolicyScopeEntry{
						{
							Kind:  "service",
							Query: "*:*",
						},
					},
				},
				RuleIds: []string{
					CreateScorecardRuleDataID,
				},
			},
			Type: datadogV2.CAMPAIGNTYPE_CAMPAIGN,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewScorecardsApi(apiClient)
	resp, r, err := api.CreateScorecardCampaign(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScorecardsApi.CreateScorecardCampaign`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ScorecardsApi.CreateScorecardCampaign`:\n%s\n", responseContent)
}
