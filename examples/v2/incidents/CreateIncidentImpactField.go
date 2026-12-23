// Create an incident impact field returns "Created" response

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
	body := datadogV2.IncidentImpactFieldRequest{
		Data: datadogV2.IncidentImpactFieldDataRequest{
			Type: datadogV2.INCIDENTIMPACTFIELDTYPE_IMPACT_FIELDS,
			Attributes: datadogV2.IncidentImpactFieldDataAttributesRequest{
				Name:        "customer_impact_scope",
				DisplayName: "Customer Impact Scope",
				FieldType:   datadogV2.INCIDENTIMPACTFIELDVALUETYPE_DROPDOWN,
				TagKey:      *datadog.NewNullableString(datadog.PtrString("env")),
				FieldChoices: []datadogV2.IncidentImpactFieldChoice{
					{
						Value:       "critical",
						DisplayName: "Critical",
						Description: datadog.PtrString("Affects all customers"),
					},
				},
			},
			Relationships: datadogV2.IncidentImpactFieldRelationshipsRequest{
				IncidentType: datadogV2.RelationshipToIncidentType{
					Data: datadogV2.RelationshipToIncidentTypeData{
						Id:   "00000000-0000-0000-0000-000000000000",
						Type: datadogV2.INCIDENTTYPETYPE_INCIDENT_TYPES,
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentImpactField", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentImpactField(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentImpactField`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentImpactField`:\n%s\n", responseContent)
}
