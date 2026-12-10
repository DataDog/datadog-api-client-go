// Aggregate cost recommendations returns "OK" response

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
	body := datadogV2.RecommendationsAggregateRequest{
		Data: datadogV2.RecommendationsAggregateRequestData{
			Attributes: datadogV2.RecommendationsAggregateRequestAttributes{
				Computes: []datadogV2.RecommendationsAggregateCompute{
					{
						Aggregation: datadogV2.RECOMMENDATIONSAGGREGATEFUNCTION_SUM,
						Expression:  datadog.PtrString("@potential_daily_savings"),
						Output:      datadog.PtrString("savings"),
					},
					{
						Aggregation: datadogV2.RECOMMENDATIONSAGGREGATEFUNCTION_COUNT,
						Output:      datadog.PtrString("recs"),
					},
				},
				Filter: datadog.PtrString("@status:Open"),
				GroupBy: []datadogV2.RecommendationsAggregateGroupBy{
					{
						Expression: "@cloud_provider",
						Limit:      datadog.PtrInt64(5),
						Sort: &datadogV2.RecommendationsAggregateSort{
							Aggregation: datadogV2.RECOMMENDATIONSAGGREGATEFUNCTION_SUM.Ptr(),
							Expression:  datadog.PtrString("@potential_daily_savings"),
							Order:       datadogV2.QUERYSORTORDER_DESC.Ptr(),
							Type:        datadogV2.RECOMMENDATIONSAGGREGATESORTTYPE_MEASURE.Ptr(),
						},
					},
					{
						Expression: "@resource_type",
						Limit:      datadog.PtrInt64(20),
						Sort: &datadogV2.RecommendationsAggregateSort{
							Aggregation: datadogV2.RECOMMENDATIONSAGGREGATEFUNCTION_SUM.Ptr(),
							Expression:  datadog.PtrString("@potential_daily_savings"),
							Order:       datadogV2.QUERYSORTORDER_DESC.Ptr(),
							Type:        datadogV2.RECOMMENDATIONSAGGREGATESORTTYPE_MEASURE.Ptr(),
						},
					},
				},
			},
			Type: datadogV2.RECOMMENDATIONSAGGREGATEREQUESTDATATYPE_RECOMMENDATIONS_AGGREGATE_REQUEST,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.AggregateCostRecommendations", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudCostManagementApi(apiClient)
	resp, r, err := api.AggregateCostRecommendations(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementApi.AggregateCostRecommendations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementApi.AggregateCostRecommendations`:\n%s\n", responseContent)
}
