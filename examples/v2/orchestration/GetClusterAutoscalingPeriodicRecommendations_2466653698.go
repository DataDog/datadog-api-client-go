// Get periodic cluster autoscaling recommendations decodes a populated response filtered by cluster ID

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
	resp, r, err := api.GetClusterAutoscalingPeriodicRecommendations(ctx, "sdk-test-cluster", *datadogV2.NewGetClusterAutoscalingPeriodicRecommendationsOptionalParameters().WithFilterClusterId("6f1e3b63-10cc-4ca6-9d64-cf73f65ed54f"))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrchestrationApi.GetClusterAutoscalingPeriodicRecommendations`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OrchestrationApi.GetClusterAutoscalingPeriodicRecommendations`:\n%s\n", responseContent)
}
