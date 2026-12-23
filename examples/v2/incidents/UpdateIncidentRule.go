// Update an incident rule returns "OK" response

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
	body := datadogV2.IncidentRulePatchRequest{
		Data: datadogV2.IncidentRulePatchDataRequest{
			Id:   uuid.MustParse("00000000-0000-0000-0000-000000000000"),
			Type: datadogV2.INCIDENTRULETYPE_INCIDENT_RULES,
			Attributes: &datadogV2.IncidentRulePatchDataAttributesRequest{
				Condition: &datadogV2.IncidentRuleQueryCondition{
					RawQuery:        *datadog.NewNullableString(datadog.PtrString("severity:SEV-1")),
					NormalizedQuery: *datadog.NewNullableString(datadog.PtrString("severity:SEV-1")),
				},
				Conditions: []datadogV2.IncidentRuleCondition{
					{
						Field: "severity",
						Values: []string{
							"SEV-1",
							"SEV-2",
						},
					},
				},
				TaskPayload: datadog.PtrString("{}"),
				Enabled:     datadog.PtrBool(true),
				Trigger:     datadogV2.INCIDENTRULETRIGGERTYPE_INCIDENT_CREATED_TRIGGER.Ptr(),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateIncidentRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.UpdateIncidentRule(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.UpdateIncidentRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.UpdateIncidentRule`:\n%s\n", responseContent)
}
