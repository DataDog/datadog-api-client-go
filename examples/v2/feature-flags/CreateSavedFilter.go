// Create a saved filter returns "Created" response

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
	body := datadogV2.CreateSavedFilterRequest{
		Data: datadogV2.CreateSavedFilterData{
			Type: datadogV2.SAVEDFILTERDATATYPE_SAVED_FILTERS,
			Attributes: datadogV2.CreateSavedFilterAttributes{
				Name:         "Early access users",
				Description:  datadog.PtrString("Users selected by email address or organization ID."),
				CreationType: datadogV2.SAVEDFILTERCREATIONTYPE_RULES.Ptr(),
				TargetingRules: []datadogV2.SavedFilterTargetingRuleRequest{
					{
						Conditions: []datadogV2.SavedFilterConditionRequest{
							{
								Operator:  datadogV2.SAVEDFILTERCONDITIONOPERATOR_ONE_OF,
								Attribute: "user_id",
								Value: []string{
									"test-user-1",
									"test-user-2",
								},
							},
						},
					},
				},
				MigrationMetadata: map[string]interface{}{
					"provider":    "launchdarkly",
					"segment_key": "early-access-users",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewFeatureFlagsApi(apiClient)
	resp, r, err := api.CreateSavedFilter(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FeatureFlagsApi.CreateSavedFilter`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `FeatureFlagsApi.CreateSavedFilter`:\n%s\n", responseContent)
}
