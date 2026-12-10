// Create a GPU benchmark returns "Created" response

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
	body := datadogV2.GpuBenchmarkCreateRequest{
		Data: datadogV2.GpuBenchmarkCreateData{
			Attributes: datadogV2.GpuBenchmarkCreateAttributes{
				Deployment: &datadogV2.GpuBenchmarkDeployment{
					Datacenter: datadog.PtrString("us-east-1"),
					Env:        datadog.PtrString("prod"),
					Name:       "llama-70b-vllm",
					Namespace:  datadog.PtrString("inference"),
					Source:     datadogV2.GPUBENCHMARKDEPLOYMENTSOURCE_VLLM,
					TagKey:     datadogV2.GPUBENCHMARKDEPLOYMENTTAGKEY_SERVICE,
				},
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
				Gpu: &datadogV2.GpuBenchmarkGpu{
					Count:        datadog.PtrInt64(8),
					HourPriceUsd: datadog.PtrFloat64(5.5),
					Type:         datadog.PtrString("B200"),
				},
				Location: &datadogV2.GpuBenchmarkLocation{
					OrchClusterId: datadog.PtrUUID(uuid.MustParse("9f2b3c1e-6a2d-4c7e-9a1f-2b3c4d5e6f70")),
					Type:          datadogV2.GPUBENCHMARKLOCATIONTYPE_DATADOG,
				},
				MaxDurationSeconds: datadog.PtrInt64(600),
				Name:               "Llama 70B on H100",
				Schedule: &datadogV2.GpuBenchmarkScheduleInput{
					Cron:   datadog.PtrString("0 6 * * *"),
					Paused: datadog.PtrBool(false),
				},
				Tags: []string{
					"team:inference",
					"cost_center:ml-platform",
				},
				Targets: &datadogV2.GpuBenchmarkTargets{
					ItlMs:  datadog.PtrFloat64(50),
					TtftMs: datadog.PtrFloat64(500),
				},
				Workload: &datadogV2.GpuBenchmarkWorkload{
					Concurrency: 8,
					Dataset: &datadogV2.GpuBenchmarkWorkloadDataset{
						DatasetId: uuid.MustParse("3f8b2c1e-6d4a-4e9b-8c7f-1a2b3c4d5e6f"),
						Replay:    datadogV2.GPUBENCHMARKDATASETREPLAY_CONCURRENCY.Ptr(),
					},
					DatasetEntries: datadog.PtrInt64(1000),
					ForceMinTokens: datadog.PtrBool(false),
					InputTokens: datadogV2.GpuBenchmarkDistribution{
						Mean:   1024,
						Stddev: datadog.PtrInt64(0),
					},
					OutputTokens: datadogV2.GpuBenchmarkDistribution{
						Mean:   1024,
						Stddev: datadog.PtrInt64(0),
					},
					RandomSeed:   datadog.PtrInt64(42),
					RequestCount: 1000,
					Scenario: &datadogV2.GpuBenchmarkScenario{
						Context:         datadogV2.GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_1M.Ptr(),
						DurationSeconds: datadog.PtrInt64(1800),
						Name:            datadogV2.GPUBENCHMARKSCENARIONAME_AGENTX,
					},
					Turns: &datadogV2.GpuBenchmarkDistribution{
						Mean:   1024,
						Stddev: datadog.PtrInt64(0),
					},
					WarmupConcurrency:  datadog.PtrInt64(4),
					WarmupRequestCount: 10,
				},
			},
			Type: datadogV2.GPUBENCHMARKTYPE_GPU_BENCHMARKS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateGPUBenchmark", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.CreateGPUBenchmark(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.CreateGPUBenchmark`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.CreateGPUBenchmark`:\n%s\n", responseContent)
}
