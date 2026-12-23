// Create an incident Google Chat configuration returns "Created" response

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
	body := datadogV2.IncidentGoogleChatConfigurationRequest{
		Data: datadogV2.IncidentGoogleChatConfigurationDataRequest{
			Type: datadogV2.INCIDENTGOOGLECHATCONFIGURATIONTYPE_GOOGLE_CHAT_CONFIGURATIONS,
			Attributes: datadogV2.IncidentGoogleChatConfigurationDataAttributesRequest{
				DomainId:              "my-domain",
				SpaceNameTemplate:     "{{incident.title}}",
				SpaceTimeZone:         "America/New_York",
				SpaceTargetAudienceId: "123456789",
			},
			Relationships: datadogV2.IncidentGoogleChatConfigurationRelationshipsRequest{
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
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentGoogleChatConfiguration", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentGoogleChatConfiguration(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentGoogleChatConfiguration`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentGoogleChatConfiguration`:\n%s\n", responseContent)
}
