// Update an incident timestamp override returns "OK" response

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
	body := datadogV2.IncidentTimestampOverridePatchRequest{
		Data: datadogV2.IncidentTimestampOverridePatchDataRequest{
			Id:   uuid.MustParse("00000000-0000-0000-0000-000000000000"),
			Type: datadogV2.INCIDENTTIMESTAMPOVERRIDETYPE_INCIDENTS_TIMESTAMP_OVERRIDES,
			Attributes: &datadogV2.IncidentTimestampOverridePatchDataAttributesRequest{
				TimestampValue: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateTimestampOverride", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateTimestampOverride(ctx, "incident_id", uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateTimestampOverride`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateTimestampOverride`:\n%s\n", responseContent)
}
