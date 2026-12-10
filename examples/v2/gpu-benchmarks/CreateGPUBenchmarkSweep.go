// Start a GPU benchmark sweep returns "Accepted" response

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
	body := datadogV2.GpuBenchmarkSweepCreateRequest{
		Data: datadogV2.GpuBenchmarkSweepCreateData{
			Attributes: datadogV2.GpuBenchmarkSweepCreateAttributes{
				ConcurrencyLevels: []int64{
					1,
					2,
					4,
					8,
					16,
					32,
					64,
				},
				GoodputThreshold: datadog.PtrFloat64(0.95),
				Kind:             datadogV2.GPUBENCHMARKSWEEPKIND_SEARCH,
				MaxConcurrency:   datadog.PtrInt64(64),
				MinConcurrency:   datadog.PtrInt64(1),
			},
			Type: datadogV2.GPUBENCHMARKSWEEPTYPE_GPU_BENCHMARK_SWEEPS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateGPUBenchmarkSweep", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.CreateGPUBenchmarkSweep(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body, *datadogV2.NewCreateGPUBenchmarkSweepOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.CreateGPUBenchmarkSweep`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.CreateGPUBenchmarkSweep`:\n%s\n", responseContent)
}
