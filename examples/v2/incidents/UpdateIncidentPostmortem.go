// Update incident postmortem returns "OK" response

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
	// there is a valid "incident" in the system
	IncidentDataID := os.Getenv("INCIDENT_DATA_ID")

	// there is a valid "incident_postmortem" in the system
	IncidentPostmortemDataID := os.Getenv("INCIDENT_POSTMORTEM_DATA_ID")

	body := datadogV2.IncidentPostmortemUpdateRequest{
		Data: datadogV2.IncidentPostmortemUpdateData{
			Id:   datadog.PtrString(IncidentPostmortemDataID),
			Type: datadogV2.INCIDENTPOSTMORTEMTYPE_INCIDENT_POSTMORTEMS,
			Attributes: datadogV2.IncidentPostmortemUpdateAttributes{
				Status: datadogV2.INCIDENTPOSTMORTEMSTATUS_COMPLETED.Ptr(),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateIncidentPostmortem", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateIncidentPostmortem(ctx, IncidentDataID, body, *datadogV2.NewUpdateIncidentPostmortemOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateIncidentPostmortem`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateIncidentPostmortem`:\n%s\n", responseContent)
}
