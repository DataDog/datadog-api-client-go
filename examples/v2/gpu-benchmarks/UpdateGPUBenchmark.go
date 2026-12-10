// Update a GPU benchmark returns "OK" response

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
	// there is a valid "gpu_benchmark" in the system
	GpuBenchmarkDataID := uuid.MustParse(os.Getenv("GPU_BENCHMARK_DATA_ID"))

	body := datadogV2.GpuBenchmarkUpdateRequest{
		Data: datadogV2.GpuBenchmarkUpdateData{
			Id:   GpuBenchmarkDataID,
			Type: datadogV2.GPUBENCHMARKTYPE_GPU_BENCHMARKS,
			Attributes: datadogV2.GpuBenchmarkUpdateAttributes{
				Name: datadog.PtrString("Example-GPU-Benchmark-renamed"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateGPUBenchmark", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.UpdateGPUBenchmark(ctx, GpuBenchmarkDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.UpdateGPUBenchmark`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.UpdateGPUBenchmark`:\n%s\n", responseContent)
}
