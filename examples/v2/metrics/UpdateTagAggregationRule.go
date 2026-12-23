// Update a tag aggregation rule returns "OK" response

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
	body := datadogV2.MetricTagAggregationRuleUpdateRequest{
		Data: datadogV2.MetricTagAggregationRuleUpdateData{
			Type: datadogV2.METRICTAGAGGREGATIONRULETYPE_METRIC_TAG_AGGREGATION_RULES,
			Id:   "abc",
			Attributes: datadogV2.MetricTagAggregationRuleUpdateAttributes{
				RuleName: datadog.PtrString("my-rule"),
				MetricsToAdd: []string{
					"my.metric",
				},
				MetricsToRemove: []string{
					"my.other.metric",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateTagAggregationRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewMetricsApi(apiClient)
	resp, r, err := api.UpdateTagAggregationRule(ctx, "id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsApi.UpdateTagAggregationRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `MetricsApi.UpdateTagAggregationRule`:\n%s\n", responseContent)
}
