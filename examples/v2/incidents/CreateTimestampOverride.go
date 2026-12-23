// Create an incident timestamp override returns "Created" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	body := datadogV2.IncidentTimestampOverrideRequest{
		Data: datadogV2.IncidentTimestampOverrideDataRequest{
			Type: datadogV2.INCIDENTTIMESTAMPOVERRIDETYPE_INCIDENTS_TIMESTAMP_OVERRIDES,
			Attributes: datadogV2.IncidentTimestampOverrideDataAttributesRequest{
				TimestampType:  datadogV2.INCIDENTTIMESTAMPTYPE_DETECTED,
				TimestampValue: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateTimestampOverride", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateTimestampOverride(ctx, "incident_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateTimestampOverride`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateTimestampOverride`:\n%s\n", responseContent)
}
