// Import incident user-defined field values returns "Created" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.ImportIncidentUserDefinedFieldValues", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewIncidentsApi(apiClient)
	resp, r, err := api.ImportIncidentUserDefinedFieldValues(ctx, "00000000-0000-0000-0000-000000000000", func() io.Reader { fp, _ := os.Open("incident-user-defined-field-values.csv"); return fp }(), *datadogV2.NewImportIncidentUserDefinedFieldValuesOptionalParameters().WithColumnName("service"))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.ImportIncidentUserDefinedFieldValues`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.ImportIncidentUserDefinedFieldValues`:\n%s\n", responseContent)
}
