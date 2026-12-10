// Upload a GPU benchmark dataset part returns "OK" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UploadGPUBenchmarkDatasetPart", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGPUBenchmarksApi(apiClient)
	resp, r, err := api.UploadGPUBenchmarkDatasetPart(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), 9223372036854775807, func() io.Reader { fp, _ := os.Open("gpu-benchmark-dataset-part.jsonl"); return fp }())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GPUBenchmarksApi.UploadGPUBenchmarkDatasetPart`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GPUBenchmarksApi.UploadGPUBenchmarkDatasetPart`:\n%s\n", responseContent)
}
