// Replace an Agent filtering rule returns "OK" response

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
	body := datadogV2.MetricAgentFilteringRuleReplaceRequest{
		Data: datadogV2.MetricAgentFilteringRuleReplaceData{
			Type: datadogV2.METRICAGENTFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES,
			Id:   "abc",
			Attributes: datadogV2.MetricAgentFilteringRuleReplaceAttributes{
				Name: datadog.PtrString("my-rule"),
				Entries: []datadogV2.MetricAgentFilteringEntryInput{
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
	configuration.SetUnstableOperationEnabled("v2.UpdateAgentFilteringRuleEntries", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewMetricsFilteringApi(apiClient)
	resp, r, err := api.UpdateAgentFilteringRuleEntries(ctx, "id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsFilteringApi.UpdateAgentFilteringRuleEntries`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `MetricsFilteringApi.UpdateAgentFilteringRuleEntries`:\n%s\n", responseContent)
}
