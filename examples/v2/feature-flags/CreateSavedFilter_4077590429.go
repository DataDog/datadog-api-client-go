// Create a saved filter stores a saved list and migration metadata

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
				Name: "Test create saved filter Example-Feature-Flag",
				TargetingRules: []datadogV2.SavedFilterTargetingRuleRequest{
					{
						Conditions: []datadogV2.SavedFilterConditionRequest{
							{
								Operator:  datadogV2.SAVEDFILTERCONDITIONOPERATOR_ONE_OF,
								Attribute: "test_saved_filter_example-feature-flag",
								Value: []string{
									"test-user-1",
									"test-user-2",
								},
							},
						},
					},
				},
				CreationType:      *datadogV2.NewNullableCreateSavedFilterCreationType(datadogV2.CREATESAVEDFILTERCREATIONTYPE_LIST.Ptr()),
				Description:       *datadog.NewNullableString(datadog.PtrString("Synthetic migration test.")),
				MigrationMetadata: map[string]interface{}{"provider": "synthetic", "segment_key": "test-list"},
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
