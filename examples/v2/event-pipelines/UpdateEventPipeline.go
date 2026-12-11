// Update an event pipeline returns "OK" response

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

	body := datadogV2.EventPipelineUpdateRequest{
		Data: datadogV2.EventPipelineUpdateData{
			Id:   EventPipelineDataID,
			Type: datadogV2.EVENTPIPELINETYPE_EVENT_PIPELINE,
			Attributes: datadogV2.EventPipelineUpdateAttributes{
				Name:      "Example-Event-Pipeline-updated",
				IsEnabled: datadog.PtrBool(false),
				Filter: &datadogV2.EventPipelineFilter{
					Query: datadog.PtrString("source:datadog-api-client-test"),
				},
				Processors: []datadogV2.EventPipelineProcessor{
					datadogV2.EventPipelineProcessor{
						EventPipelineStatusRemapper: &datadogV2.EventPipelineStatusRemapper{
							Type:      datadogV2.EVENTPIPELINESTATUSREMAPPERTYPE_STATUS_REMAPPER,
							Name:      datadog.PtrString("Remap status"),
							IsEnabled: datadog.PtrBool(true),
							Sources: []string{
								"state",
							},
						}},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateEventPipeline", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewEventPipelinesApi(apiClient)
	resp, r, err := api.UpdateEventPipeline(ctx, EventPipelineDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventPipelinesApi.UpdateEventPipeline`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `EventPipelinesApi.UpdateEventPipeline`:\n%s\n", responseContent)
}
