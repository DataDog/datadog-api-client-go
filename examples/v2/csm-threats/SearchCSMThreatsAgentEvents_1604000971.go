// Search Workload Protection agent events returns "OK" response with pagination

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
	body := datadogV2.CSMThreatsAgentEventsSearchRequest{
		Filter: &datadogV2.CSMThreatsAgentEventsQueryFilter{
			From:                  datadog.PtrString("now-15m"),
			IncludeInternalEvents: datadog.PtrBool(false),
			Query:                 datadog.PtrString("@evt.name:exec"),
			To:                    datadog.PtrString("now"),
		},
		Options: &datadogV2.CSMThreatsAgentEventsQueryOptions{
			TimeOffset: datadog.PtrInt64(3600),
		},
		Page: &datadogV2.CSMThreatsAgentEventsQueryPageOptions{
			Cursor: datadog.PtrString("eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ=="),
			Limit:  datadog.PtrInt32(25),
		},
		Sort: datadogV2.CSMTHREATSAGENTEVENTSSORT_TIMESTAMP_ASCENDING.Ptr(),
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCSMThreatsApi(apiClient)
	resp, _ := api.SearchCSMThreatsAgentEventsWithPagination(ctx, *datadogV2.NewSearchCSMThreatsAgentEventsOptionalParameters().WithBody(body))

	for paginationResult := range resp {
		if paginationResult.Error != nil {
			fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsApi.SearchCSMThreatsAgentEvents`: %v\n", paginationResult.Error)
		}
		responseContent, _ := json.MarshalIndent(paginationResult.Item, "", "  ")
		fmt.Fprintf(os.Stdout, "%s\n", responseContent)
	}
}
