// Update an existing scorecard rule returns "Rule updated successfully" response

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
	body := datadogV2.UpdateRuleRequest{
		Data: &datadogV2.UpdateRuleRequestData{
			Type: datadogV2.RULETYPE_RULE.Ptr(),
			Attributes: &datadogV2.RuleAttributesRequest{
				Name:          datadog.PtrString("Team Defined"),
				Enabled:       datadog.PtrBool(true),
				ScorecardId:   datadog.PtrString("q8MQxk8TCqrHnWkp"),
				ScorecardName: datadog.PtrString("Deployments automated via Deployment Trains"),
				Level:         datadog.PtrInt32(2),
				PolicyScope: &datadogV2.ScorecardPolicyScope{
					Scopes: []datadogV2.ScorecardPolicyScopeEntry{
						{
							Kind:  "service",
							Query: "team:my-team",
						},
					},
				},
				PolicyType:       datadogV2.RULEPOLICYTYPE_DDSQL.Ptr(),
				PolicyDefinition: datadog.PtrString("SELECT 'service' AS entity_kind, service.name AS entity_key, CASE WHEN service.name IN (SELECT service_name FROM dd.service_deployments) THEN 'pass' ELSE 'fail' END AS state FROM dd.services AS service WHERE service.is_archived = FALSE"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewScorecardsApi(apiClient)
	resp, r, err := api.UpdateScorecardRule(ctx, "rule_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScorecardsApi.UpdateScorecardRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ScorecardsApi.UpdateScorecardRule`:\n%s\n", responseContent)
}
