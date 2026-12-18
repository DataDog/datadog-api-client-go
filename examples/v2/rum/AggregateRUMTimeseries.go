// Aggregate RUM session timeseries returns "Successful response" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewRUMApi(apiClient)
	resp, r, err := api.AggregateRUMTimeseries(ctx, uuid.MustParse("00000000-0000-0000-0000-000000000000"), uuid.MustParse("15941ba1-e256-4701-9443-96c824b13e88"), datadogV2.RUMTIMESERIESNAME_CPU, 1785924000000, 1785924001000, []datadogV2.RUMTimeseriesAggregation{
		datadogV2.RUMTIMESERIESAGGREGATION_MIN,
		datadogV2.RUMTIMESERIESAGGREGATION_MAX,
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMApi.AggregateRUMTimeseries`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `RUMApi.AggregateRUMTimeseries`:\n%s\n", responseContent)
}
