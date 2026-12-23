// Create an incident rule returns "Created" response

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
	body := datadogV2.IncidentRuleRequest{
		Data: datadogV2.IncidentRuleDataRequest{
			Type: datadogV2.INCIDENTRULETYPE_INCIDENT_RULES,
			Attributes: datadogV2.IncidentRuleDataAttributesRequest{
				ExecutionType:      datadogV2.INCIDENTRULEEXECUTIONTYPE_SINGLE_EXECUTION,
				ConditionTableType: 1,
				Condition: datadogV2.IncidentRuleQueryCondition{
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
				MatchAnyCondition: datadog.PtrBool(false),
				TaskId:            datadogV2.INCIDENTRULETASKIDTYPE_NOTIFY_INCIDENT_HANDLES_JOB,
				TaskPayload:       "{}",
				Enabled:           true,
				IncidentTypeUuid:  *datadog.NewNullableUUID(datadog.PtrUUID(uuid.MustParse("00000000-0000-0000-0000-000000000000"))),
				Trigger:           datadogV2.INCIDENTRULETRIGGERTYPE_INCIDENT_CREATED_TRIGGER.Ptr(),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentRule(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentRule`:\n%s\n", responseContent)
}
