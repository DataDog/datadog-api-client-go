// Link a page to an incident returns "Created" response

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
	body := datadogV2.IncidentOnCallPageLinkRequest{
		Data: datadogV2.IncidentOnCallPageDataRequest{
			Id:   "PAGE-12345",
			Type: datadogV2.INCIDENTONCALLPAGETYPE_PAGE,
			Attributes: &datadogV2.IncidentOnCallPageDataAttributesRequest{
				Key:    datadog.PtrString("PAGE-12345"),
				TeamId: datadog.PtrString("team-abc-123"),
				PageTarget: &datadogV2.IncidentOnCallPageTarget{
					Type:       "team_handle",
					Identifier: "my-oncall-team",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.LinkPageToIncident", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.LinkPageToIncident(ctx, "incident_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.LinkPageToIncident`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.LinkPageToIncident`:\n%s\n", responseContent)
}
