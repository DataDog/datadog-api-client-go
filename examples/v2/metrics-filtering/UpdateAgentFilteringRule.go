// Update an Agent filtering rule returns "OK" response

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
	body := datadogV2.MetricAgentFilteringRuleUpdateRequest{
		Data: datadogV2.MetricAgentFilteringRuleUpdateData{
			Type: datadogV2.METRICAGENTFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES,
			Id:   "abc",
			Attributes: datadogV2.MetricAgentFilteringRuleUpdateAttributes{
				Name: datadog.PtrString("my-rule"),
				EntriesToAdd: []datadogV2.MetricAgentFilteringEntryInput{
					{
						Type:  datadogV2.METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_PREFIXES,
						Value: "myapp.",
					},
				},
				EntriesToRemove: []datadogV2.MetricAgentFilteringEntryInput{
					{
						Type:  datadogV2.METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_PREFIXES,
						Value: "myapp.",
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateAgentFilteringRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewMetricsFilteringApi(apiClient)
	resp, r, err := api.UpdateAgentFilteringRule(ctx, "id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsFilteringApi.UpdateAgentFilteringRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `MetricsFilteringApi.UpdateAgentFilteringRule`:\n%s\n", responseContent)
}
