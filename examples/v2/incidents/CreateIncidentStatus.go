// Create an incident status returns "Created" response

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
	// there is a valid "incident_type" in the system
	IncidentTypeDataID := os.Getenv("INCIDENT_TYPE_DATA_ID")

	body := datadogV2.IncidentStatusRequest{
		Data: datadogV2.IncidentStatusDataRequest{
			Type: datadogV2.INCIDENTSTATUSTYPE_INCIDENT_STATUSES,
			Attributes: datadogV2.IncidentStatusDataAttributesRequest{
				Name:        "Example-Incident",
				Description: *datadog.NewNullableString(datadog.PtrString("The team is investigating the cause of the incident.")),
				Color:       datadogV2.INCIDENTSTATUSCOLOR_RED,
				Category:    datadogV2.INCIDENTSTATUSCATEGORY_LIVE,
				IsDefault:   datadog.PtrBool(false),
				Enabled:     datadog.PtrBool(true),
			},
			Relationships: datadogV2.IncidentStatusRelationshipsRequest{
				IncidentType: datadogV2.IncidentStatusIncidentTypeRelationship{
					Data: datadogV2.IncidentStatusIncidentTypeRelationshipData{
						Id:   IncidentTypeDataID,
						Type: datadogV2.INCIDENTTYPETYPE_INCIDENT_TYPES,
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentStatus", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentStatus(ctx, body, *datadogV2.NewCreateIncidentStatusOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentStatus`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentStatus`:\n%s\n", responseContent)
}
