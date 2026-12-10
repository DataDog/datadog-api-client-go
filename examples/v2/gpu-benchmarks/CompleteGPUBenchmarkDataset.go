// Complete a GPU benchmark dataset upload returns "OK" response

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
	body := datadogV2.GpuBenchmarkDatasetCompleteRequest{
		Data: datadogV2.GpuBenchmarkDatasetCompleteData{
			Attributes: datadogV2.GpuBenchmarkDatasetCompleteAttributes{
				PartCount: 3,
			},
			Id:   uuid.MustParse("00000000-0000-0000-0000-000000000000"),
			Type: datadogV2.GPUBENCHMARKDATASETTYPE_GPU_BENCHMARK_DATASETS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CompleteGPUBenchmarkDataset", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.CompleteGPUBenchmarkDataset(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.CompleteGPUBenchmarkDataset`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.CompleteGPUBenchmarkDataset`:\n%s\n", responseContent)
}
