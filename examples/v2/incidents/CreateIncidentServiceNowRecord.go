// Create an incident ServiceNow record returns "Created" response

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
	body := datadogV2.IncidentServiceNowRecordRequest{
		Data: datadogV2.IncidentServiceNowRecordDataRequest{
			Type: datadogV2.INCIDENTSERVICENOWRECORDPROMPTTYPE_INCIDENT_SERVICENOW_RECORD_PROMPT,
			Attributes: datadogV2.IncidentServiceNowRecordDataAttributesRequest{
				InstanceName:             "my-instance",
				AssignmentGroup:          "IT Support",
				ConfigurationItemMapping: "my-service",
				RecordId:                 datadog.PtrString("abc123def456"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateIncidentServiceNowRecord", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.CreateIncidentServiceNowRecord(ctx, "incident_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateIncidentServiceNowRecord`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateIncidentServiceNowRecord`:\n%s\n", responseContent)
}
