// Get an event pipeline returns "OK" response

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
	// there is a valid "event_pipeline" in the system
	EventPipelineDataID := os.Getenv("EVENT_PIPELINE_DATA_ID")

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.GetEventPipeline", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewEventPipelinesApi(apiClient)
	resp, r, err := api.GetEventPipeline(ctx, EventPipelineDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventPipelinesApi.GetEventPipeline`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `EventPipelinesApi.GetEventPipeline`:\n%s\n", responseContent)
}
