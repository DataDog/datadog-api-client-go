// Test the connection to an endpoint returns "OK" response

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
	body := datadogV2.GpuBenchmarkConnectionTestRequest{
		Data: datadogV2.GpuBenchmarkConnectionTestCreateData{
			Attributes: datadogV2.GpuBenchmarkConnectionTestCreateAttributes{
				Endpoint: datadogV2.GpuBenchmarkEndpointInput{
					ExtraBody: map[string]interface{}{
						"temperature": 0,
						"top_p":       1,
					},
					Headers: []datadogV2.GpuBenchmarkHeaderInput{
						{
							Name:  "Authorization",
							Value: datadog.PtrString("Bearer <token>"),
						},
					},
					Model: "meta-llama/Llama-3.1-8B-Instruct",
					ServerMetricsUrls: []string{
						"http://llama-70b-vllm-worker.inference.svc:8000/metrics",
					},
					Streaming: datadog.PtrBool(true),
					Url:       "https://inference.example.com/v1",
				},
			},
			Type: datadogV2.GPUBENCHMARKCONNECTIONTESTTYPE_GPU_BENCHMARK_CONNECTION_TESTS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.TestGPUBenchmarkConnection", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.TestGPUBenchmarkConnection(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.TestGPUBenchmarkConnection`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.TestGPUBenchmarkConnection`:\n%s\n", responseContent)
}
