// Update a Server filtering rule returns "OK" response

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
	body := datadogV2.MetricServerFilteringRuleUpdateRequest{
		Data: datadogV2.MetricServerFilteringRuleUpdateData{
			Type: datadogV2.METRICSERVERFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES,
			Id:   "550e8400-e29b-41d4-a716-446655440000",
			Attributes: datadogV2.MetricServerFilteringRuleUpdateAttributes{
				Name: datadog.PtrString("my-rule"),
				EntriesToAdd: []datadogV2.MetricServerFilteringEntryInput{
					{
						Type:  datadogV2.METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_PREFIXES,
						Value: "myapp.",
					},
				},
				EntriesToRemove: []datadogV2.MetricServerFilteringEntryInput{
					{
						Type:  datadogV2.METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_PREFIXES,
						Value: "myapp.",
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateServerFilteringRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewMetricsFilteringApi(apiClient)
	resp, r, err := api.UpdateServerFilteringRule(ctx, "id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsFilteringApi.UpdateServerFilteringRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `MetricsFilteringApi.UpdateServerFilteringRule`:\n%s\n", responseContent)
}
