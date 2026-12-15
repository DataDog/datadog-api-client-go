// Delete an event pipeline returns "No Content" response

package main

import (
	"context"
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
	configuration.SetUnstableOperationEnabled("v2.DeleteEventPipeline", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewEventPipelinesApi(apiClient)
	r, err := api.DeleteEventPipeline(ctx, EventPipelineDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventPipelinesApi.DeleteEventPipeline`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
