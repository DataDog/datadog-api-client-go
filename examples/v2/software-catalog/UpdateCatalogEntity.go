// Patch an entity returns "ACCEPTED" response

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
	// there is a valid "entity" in the system
	EntityData0AttributesName := os.Getenv("ENTITY_DATA_0_ATTRIBUTES_NAME")

	body := datadogV2.UpdateCatalogEntityRequest{
		ApiVersion: "v3",
		Kind:       "service",
		Metadata: datadogV2.UpdateCatalogEntityRequestMetadata{
			Name: EntityData0AttributesName,
			AdditionalProperties: map[string]interface{}{
				"description": "Patched description",
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSoftwareCatalogApi(apiClient)
	resp, r, err := api.UpdateCatalogEntity(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogApi.UpdateCatalogEntity`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SoftwareCatalogApi.UpdateCatalogEntity`:\n%s\n", responseContent)
}
