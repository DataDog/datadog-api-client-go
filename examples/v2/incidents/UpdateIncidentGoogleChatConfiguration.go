// Update an incident Google Chat configuration returns "OK" response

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
	body := datadogV2.IncidentGoogleChatConfigurationPatchRequest{
		Data: datadogV2.IncidentGoogleChatConfigurationPatchDataRequest{
			Id:   uuid.MustParse("00000000-0000-0000-0000-000000000000"),
			Type: datadogV2.INCIDENTGOOGLECHATCONFIGURATIONTYPE_GOOGLE_CHAT_CONFIGURATIONS,
			Attributes: &datadogV2.IncidentGoogleChatConfigurationPatchDataAttributesRequest{
				DomainId:              datadog.PtrString("my-domain"),
				SpaceNameTemplate:     datadog.PtrString("{{incident.title}}"),
				SpaceTimeZone:         datadog.PtrString("America/New_York"),
				SpaceTargetAudienceId: datadog.PtrString("123456789"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateIncidentGoogleChatConfiguration", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateIncidentGoogleChatConfiguration(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateIncidentGoogleChatConfiguration`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateIncidentGoogleChatConfiguration`:\n%s\n", responseContent)
}
