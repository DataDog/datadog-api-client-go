// Delete a GPU benchmark returns "No Content" response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	// there is a valid "gpu_benchmark" in the system
	GpuBenchmarkDataID := uuid.MustParse(os.Getenv("GPU_BENCHMARK_DATA_ID"))

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.DeleteGPUBenchmark", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	r, err := api.DeleteGPUBenchmark(ctx, GpuBenchmarkDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.DeleteGPUBenchmark`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
