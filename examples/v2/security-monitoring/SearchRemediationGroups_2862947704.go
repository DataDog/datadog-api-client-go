// Search remediation groups filtered by status and assignee returns "OK" response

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
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.SearchRemediationGroups", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.SearchRemediationGroups(ctx, *datadogV2.NewSearchRemediationGroupsOptionalParameters().WithFilterStatus([]datadogV2.RemediationGroupStatus{
		datadogV2.REMEDIATIONGROUPSTATUS_TRIAGE,
		datadogV2.REMEDIATIONGROUPSTATUS_OPEN,
	}).WithFilterAssigneeId([]string{
		"unassigned",
	}))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.SearchRemediationGroups`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.SearchRemediationGroups`:\n%s\n", responseContent)
}
