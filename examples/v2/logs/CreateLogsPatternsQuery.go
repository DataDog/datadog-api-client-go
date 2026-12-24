// Start a logs patterns query returns "OK" response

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
	body := datadogV2.LogsPatternsQueryRequest{
		Data: datadogV2.LogsPatternsQueryRequestData{
			Type: datadogV2.LOGSPATTERNSQUERYTYPE_LOGS_PATTERNS_QUERY,
			Attributes: datadogV2.LogsPatternsQueryRequestAttributes{
				Filter: &datadogV2.LogsQueryFilter{
					Query: datadog.PtrString("service:web-api AND @http.status_code:[200 TO 299]"),
					Indexes: []string{
						"main",
						"web",
					},
					From:        datadog.PtrString("now-15m"),
					To:          datadog.PtrString("now"),
					StorageTier: datadogV2.LOGSSTORAGETIER_INDEXES.Ptr(),
				},
				PatternField: datadog.PtrString("message"),
				GroupBy: []string{
					"service",
					"status",
				},
				Options: &datadogV2.LogsPatternsQueryOptions{
					SampleSize:        datadog.PtrInt32(10000),
					SamplesPerPattern: datadog.PtrInt32(5),
					TimeBuckets:       datadog.PtrInt32(10),
					Scaled:            datadog.PtrBool(true),
					IgnoreEmptyValues: datadog.PtrBool(true),
					Timezone:          datadog.PtrString("UTC"),
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateLogsPatternsQuery", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewLogsApi(apiClient)
	resp, r, err := api.CreateLogsPatternsQuery(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsApi.CreateLogsPatternsQuery`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `LogsApi.CreateLogsPatternsQuery`:\n%s\n", responseContent)
}
