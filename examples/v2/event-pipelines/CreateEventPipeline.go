// Create an event pipeline returns "Created" response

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
	body := datadogV2.EventPipelineCreateRequest{
		Data: datadogV2.EventPipelineCreateData{
			Type: datadogV2.EVENTPIPELINETYPE_EVENT_PIPELINE,
			Attributes: datadogV2.EventPipelineCreateAttributes{
				Name:      "Example-Event-Pipeline",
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
	configuration.SetUnstableOperationEnabled("v2.CreateEventPipeline", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewEventPipelinesApi(apiClient)
	resp, r, err := api.CreateEventPipeline(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventPipelinesApi.CreateEventPipeline`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `EventPipelinesApi.CreateEventPipeline`:\n%s\n", responseContent)
}
