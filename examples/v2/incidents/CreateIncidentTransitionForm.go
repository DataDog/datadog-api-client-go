// Create an incident transition form returns "Created" response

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
	body := datadogV2.IncidentTransitionFormRequest{
		Data: datadogV2.IncidentTransitionFormDataRequest{
			Type: datadogV2.INCIDENTTRANSITIONFORMTYPE_TRANSITION_FORMS,
			Attributes: datadogV2.IncidentTransitionFormDataAttributesRequest{
				IncidentState: "resolved",
				Elements: []datadogV2.IncidentTransitionFormElement{
					{
						ElementType: datadogV2.INCIDENTTRANSITIONFORMELEMENTTYPE_USER_DEFINED_FIELD,
						ObjectId:    "00000000-0000-0000-0000-000000000003",
						Required:    true,
					},
				},
			},
			Relationships: datadogV2.IncidentTransitionFormRelationshipsRequest{
				IncidentType: datadogV2.IncidentTransitionFormIncidentTypeRelationship{
					Data: datadogV2.IncidentTransitionFormIncidentTypeRelationshipData{
						Id:   uuid.MustParse("00000000-0000-0000-0000-000000000001"),
						Type: datadogV2.INCIDENTTYPETYPE_INCIDENT_TYPES,
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentTransitionForm", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentTransitionForm(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentTransitionForm`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentTransitionForm`:\n%s\n", responseContent)
}
