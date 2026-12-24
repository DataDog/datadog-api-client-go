// Update an incident status returns "OK" response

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
	// there is a valid "incident_status" in the system
	IncidentStatusDataID := uuid.MustParse(os.Getenv("INCIDENT_STATUS_DATA_ID"))

	body := datadogV2.IncidentStatusPatchRequest{
		Data: datadogV2.IncidentStatusPatchDataRequest{
			Id:   IncidentStatusDataID,
			Type: datadogV2.INCIDENTSTATUSTYPE_INCIDENT_STATUSES,
			Attributes: &datadogV2.IncidentStatusPatchDataAttributesRequest{
				Description: *datadog.NewNullableString(datadog.PtrString("The team is investigating the cause of the incident.")),
				Color:       datadogV2.INCIDENTSTATUSCOLOR_ORANGE.Ptr(),
				Ordinal:     datadog.PtrString("1.5"),
				Enabled:     datadog.PtrBool(true),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateIncidentStatus", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateIncidentStatus(ctx, IncidentStatusDataID, body, *datadogV2.NewUpdateIncidentStatusOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateIncidentStatus`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateIncidentStatus`:\n%s\n", responseContent)
}
