// Create a page from an incident returns "OK" response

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
	body := datadogV2.IncidentCreatePageFromIncidentRequest{
		Data: datadogV2.IncidentCreatePageFromIncidentDataRequest{
			Type: datadogV2.INCIDENTCREATEPAGEFROMINCIDENTTYPE_PAGE,
			Attributes: datadogV2.IncidentCreatePageFromIncidentDataAttributesRequest{
				IncidentPublicId: datadog.PtrString("12345"),
				Title:            datadog.PtrString("Production outage - SEV-1"),
				Description:      datadog.PtrString("A critical incident affecting production systems."),
				Services: []string{
					"web-store",
					"checkout",
				},
				Tags: []string{
					"env:prod",
				},
				Target: &datadogV2.IncidentPageTarget{
					Type:       datadogV2.INCIDENTPAGETARGETTYPE_TEAM_UUID,
					Identifier: "my-team-handle",
				},
				Role: &datadogV2.IncidentPageRoleReference{
					Type: datadogV2.INCIDENTPAGEROLETYPE_INCIDENT_USER_DEFINED_ROLES,
					Id:   uuid.MustParse("00000000-0000-0000-0000-000000000000"),
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreatePageFromIncident", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreatePageFromIncident(ctx, "incident_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreatePageFromIncident`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreatePageFromIncident`:\n%s\n", responseContent)
}
