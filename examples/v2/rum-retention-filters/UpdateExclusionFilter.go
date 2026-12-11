// Update a RUM exclusion filter returns "Updated" response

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
	// there is a valid "rum_exclusion_filter" in the system
	RumExclusionFilterDataID := os.Getenv("RUM_EXCLUSION_FILTER_DATA_ID")

	body := datadogV2.RUMExclusionFilterUpdateRequest{
		Data: datadogV2.RUMExclusionFilterUpdateData{
			Id:   RumExclusionFilterDataID,
			Type: datadogV2.RUMEXCLUSIONFILTERTYPE_EXCLUSION_FILTERS,
			Attributes: datadogV2.RUMExclusionFilterUpdateAttributes{
				Enabled: datadog.PtrBool(false),
				Name:    datadog.PtrString("Example-RUM-Retention-Filter-updated"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewRUMRetentionFiltersApi(apiClient)
	resp, r, err := api.UpdateExclusionFilter(ctx, uuid.MustParse("a33671aa-24fd-4dcd-ba4b-5bbdbafe7690"), RumExclusionFilterDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMRetentionFiltersApi.UpdateExclusionFilter`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `RUMRetentionFiltersApi.UpdateExclusionFilter`:\n%s\n", responseContent)
}
