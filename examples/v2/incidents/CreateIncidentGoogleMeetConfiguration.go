// Create an incident Google Meet configuration returns "Created" response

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
	body := datadogV2.IncidentGoogleMeetConfigurationRequest{
		Data: datadogV2.IncidentGoogleMeetConfigurationDataRequest{
			Type: datadogV2.INCIDENTGOOGLEMEETCONFIGURATIONTYPE_GOOGLE_MEET_CONFIGURATIONS,
			Attributes: datadogV2.IncidentGoogleMeetConfigurationDataAttributesRequest{
				AllowManualMeetingCreation: true,
				AutoSummarize:              false,
			},
			Relationships: datadogV2.IncidentGoogleMeetConfigurationRelationshipsRequest{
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
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentGoogleMeetConfiguration", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentGoogleMeetConfiguration(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentGoogleMeetConfiguration`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentGoogleMeetConfiguration`:\n%s\n", responseContent)
}
