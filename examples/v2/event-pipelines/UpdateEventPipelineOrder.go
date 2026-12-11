// Update the event pipeline order returns "OK" response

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
	// there is a valid "event_pipeline_order" in the system
	EventPipelineOrderAttributesPipelineIds0 := os.Getenv("EVENT_PIPELINE_ORDER_ATTRIBUTES_PIPELINE_IDS_0")

	body := datadogV2.EventPipelineOrderUpdateRequest{
		Data: datadogV2.EventPipelineOrderUpdateData{
			Type: datadogV2.EVENTPIPELINEORDERTYPE_EVENT_PIPELINE_ORDER,
			Attributes: datadogV2.EventPipelineOrderAttributes{
				PipelineIds: []string{
					EventPipelineOrderAttributesPipelineIds0,
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateEventPipelineOrder", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewEventPipelinesApi(apiClient)
	resp, r, err := api.UpdateEventPipelineOrder(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventPipelinesApi.UpdateEventPipelineOrder`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `EventPipelinesApi.UpdateEventPipelineOrder`:\n%s\n", responseContent)
}
