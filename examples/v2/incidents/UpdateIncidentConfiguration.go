// Update an incident configuration returns "OK" response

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
	body := datadogV2.IncidentConfigurationPatchRequest{
		Data: datadogV2.IncidentConfigurationPatchDataRequest{
			Id:   uuid.MustParse("00000000-0000-0000-0000-000000000000"),
			Type: datadogV2.INCIDENTCONFIGURATIONTYPE_INCIDENTS_CONFIGURATIONS,
			Attributes: &datadogV2.IncidentConfigurationPatchDataAttributesRequest{
				IncludeInSearch:          datadog.PtrBool(true),
				IncludeInAnalytics:       datadog.PtrBool(true),
				ExecuteIntegrations:      datadog.PtrBool(true),
				ExecuteNotificationRules: datadog.PtrBool(true),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateIncidentConfiguration", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateIncidentConfiguration(ctx, "incident_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateIncidentConfiguration`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateIncidentConfiguration`:\n%s\n", responseContent)
}
