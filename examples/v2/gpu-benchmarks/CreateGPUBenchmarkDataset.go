// Create a GPU benchmark dataset returns "Created" response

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
	body := datadogV2.GpuBenchmarkDatasetCreateRequest{
		Data: datadogV2.GpuBenchmarkDatasetCreateData{
			Attributes: datadogV2.GpuBenchmarkDatasetCreateAttributes{
				Format:        datadogV2.GPUBENCHMARKDATASETFORMAT_MOONCAKE_TRACE,
				HasTimestamps: datadog.PtrBool(true),
				Location: &datadogV2.GpuBenchmarkLocation{
					OrchClusterId: datadog.PtrUUID(uuid.MustParse("9f2b3c1e-6a2d-4c7e-9a1f-2b3c4d5e6f70")),
					Type:          datadogV2.GPUBENCHMARKLOCATIONTYPE_DATADOG,
				},
				Name: "Production chat traffic",
				Volume: &datadogV2.GpuBenchmarkDatasetVolume{
					ClaimName: "datadog-gpu-benchmark-datasets",
					Path:      "2026-11/traces.jsonl",
				},
			},
			Type: datadogV2.GPUBENCHMARKDATASETTYPE_GPU_BENCHMARK_DATASETS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateGPUBenchmarkDataset", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.CreateGPUBenchmarkDataset(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.CreateGPUBenchmarkDataset`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.CreateGPUBenchmarkDataset`:\n%s\n", responseContent)
}
