// Update GeoIP processing configuration returns "OK" response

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
	body := datadogV2.RUMGeoIPProcessingUpdateRequest{
		Data: datadogV2.RUMGeoIPProcessingUpdateData{
			Attributes: datadogV2.RUMGeoIPProcessingUpdateAttributes{
				RemoveGeo: datadog.PtrBool(false),
				RemoveIp:  datadog.PtrBool(true),
			},
			Id:   uuid.MustParse("15941ba1-e256-4701-9443-96c824b13e88"),
			Type: datadogV2.RUMGEOIPPROCESSINGTYPE_RUM_GEOIP_PROCESSING,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewRUMApi(apiClient)
	resp, r, err := api.UpdateRUMGeoIPProcessing(ctx, uuid.MustParse("15941ba1-e256-4701-9443-96c824b13e88"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMApi.UpdateRUMGeoIPProcessing`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `RUMApi.UpdateRUMGeoIPProcessing`:\n%s\n", responseContent)
}
