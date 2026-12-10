// Get periodic cluster autoscaling recommendations returns "The latest recommendations, or an empty data array for a
// cluster that is not visible." response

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
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.GetClusterAutoscalingPeriodicRecommendations", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOrchestrationApi(apiClient)
	resp, r, err := api.GetClusterAutoscalingPeriodicRecommendations(ctx, "cascl-sdk-missing-exampleorchestration", *datadogV2.NewGetClusterAutoscalingPeriodicRecommendationsOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrchestrationApi.GetClusterAutoscalingPeriodicRecommendations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OrchestrationApi.GetClusterAutoscalingPeriodicRecommendations`:\n%s\n", responseContent)
}
