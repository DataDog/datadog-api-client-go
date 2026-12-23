// Create a Server filtering rule returns "Created" response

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
	body := datadogV2.MetricServerFilteringRuleCreateRequest{
		Data: datadogV2.MetricServerFilteringRuleCreateData{
			Type: datadogV2.METRICSERVERFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES,
			Attributes: datadogV2.MetricServerFilteringRuleCreateAttributes{
				Name: "my-rule",
				Entries: []datadogV2.MetricServerFilteringEntryInput{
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
	configuration.SetUnstableOperationEnabled("v2.CreateServerFilteringRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewMetricsFilteringApi(apiClient)
	resp, r, err := api.CreateServerFilteringRule(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsFilteringApi.CreateServerFilteringRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `MetricsFilteringApi.CreateServerFilteringRule`:\n%s\n", responseContent)
}
