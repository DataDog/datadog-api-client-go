// Declare a run's endpoint configuration returns "OK" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	body := datadogV2.GpuBenchmarkEndpointConfigRequest{
		Data: datadogV2.GpuBenchmarkEndpointConfigData{
			Attributes: datadogV2.GpuBenchmarkEndpointConfigAttributes{
				CapturedAt:    datadog.PtrTime(time.Date(2026, 11, 23, 15, 0, 0, 0, time.UTC)),
				Engine:        datadogV2.GPUBENCHMARKINFERENCEENGINE_VLLM.Ptr(),
				EngineVersion: datadog.PtrString("a6a8c560"),
				Groups: []datadogV2.GpuBenchmarkEndpointConfigGroup{
					{
						BlockSize:            datadog.PtrInt32(16),
						DataParallel:         datadog.PtrInt32(1),
						ExpertParallel:       datadog.PtrInt32(1),
						GpuMemoryUtilization: datadog.PtrFloat64(0.9),
						GpuModel:             datadog.PtrString("NVIDIA H100 80GB HBM3"),
						GpusPerReplica:       datadog.PtrInt32(8),
						Image:                datadog.PtrString("vllm/vllm-openai:v0.6.3"),
						InstanceType:         datadog.PtrString("p5.48xlarge"),
						KvCacheDtype:         datadog.PtrString("fp8"),
						KvCacheSizeTokens:    datadog.PtrInt64(1048576),
						KvOffloading:         datadog.PtrString("lmcache"),
						MaxBatchedTokens:     datadog.PtrInt32(8192),
						MaxModelLen:          datadog.PtrInt32(131072),
						MaxNumSeqs:           datadog.PtrInt32(256),
						PipelineParallel:     datadog.PtrInt32(1),
						PrefixCaching:        datadog.PtrBool(true),
						Quantization:         datadog.PtrString("fp8"),
						Replicas:             datadog.PtrInt32(2),
						Role:                 datadogV2.GPUBENCHMARKCONFIGGROUPROLE_AGGREGATED,
						Settings: []datadogV2.GpuBenchmarkEndpointConfigSetting{
							{
								Name:  "engine.hicache_size",
								Value: "120",
							},
						},
						SpeculativeDecoding: datadog.PtrString("eagle"),
						TensorParallel:      datadog.PtrInt32(8),
					},
				},
				Model:  datadog.PtrString("datadog/scout-1.0"),
				Source: datadogV2.GPUBENCHMARKENDPOINTCONFIGSOURCE_BASETEN_API,
			},
			Id:   uuid.MustParse("0c1d2e3f-4a5b-4c6d-8e7f-a0b1c2d3e4f5"),
			Type: datadogV2.GPUBENCHMARKENDPOINTCONFIGTYPE_GPU_BENCHMARK_ENDPOINT_CONFIGS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.DeclareGPUBenchmarkRunEndpointConfig", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.DeclareGPUBenchmarkRunEndpointConfig(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.DeclareGPUBenchmarkRunEndpointConfig`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.DeclareGPUBenchmarkRunEndpointConfig`:\n%s\n", responseContent)
}
