// Update a Model Lab run returns "OK" response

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
	body := datadogV2.ModelLabRunUpdateRequest{
		Data: datadogV2.ModelLabRunUpdateDataRequest{
			Id:   "42",
			Type: datadogV2.MODELLABRUNTYPE_RUNS,
			Attributes: datadogV2.ModelLabRunUpdateDataAttributesRequest{
				Name: "llama-8b sweep 3",
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateModelLabRun", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewModelLabAPIApi(apiClient)
	resp, r, err := api.UpdateModelLabRun(ctx, 42, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ModelLabAPIApi.UpdateModelLabRun`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ModelLabAPIApi.UpdateModelLabRun`:\n%s\n", responseContent)
}
