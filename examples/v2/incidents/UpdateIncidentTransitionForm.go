// Update an incident transition form returns "OK" response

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
	// there is a valid "incident_transition_form" in the system
	IncidentTransitionFormDataID := uuid.MustParse(os.Getenv("INCIDENT_TRANSITION_FORM_DATA_ID"))

	body := datadogV2.IncidentTransitionFormPatchRequest{
		Data: datadogV2.IncidentTransitionFormPatchDataRequest{
			Id:   IncidentTransitionFormDataID,
			Type: datadogV2.INCIDENTTRANSITIONFORMTYPE_TRANSITION_FORMS,
			Attributes: datadogV2.IncidentTransitionFormPatchDataAttributesRequest{
				Elements: []datadogV2.IncidentTransitionFormElement{},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateIncidentTransitionForm", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateIncidentTransitionForm(ctx, IncidentTransitionFormDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateIncidentTransitionForm`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateIncidentTransitionForm`:\n%s\n", responseContent)
}
