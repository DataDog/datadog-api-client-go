// Update holdout analysis plan returns "OK" response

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
	// there is a valid "holdout" in the system
	HoldoutDataID := uuid.MustParse(os.Getenv("HOLDOUT_DATA_ID"))

	body := datadogV2.ExperimentsHoldoutAnalysisPlanV2Request{
		Data: datadogV2.ExperimentsHoldoutAnalysisPlanV2RequestData{
			Attributes: datadogV2.ExperimentsHoldoutAnalysisPlanV2Attributes{
				ConfidenceLevel: datadog.PtrFloat64(0.9),
				IsCupedEnabled:  datadog.PtrBool(true),
			},
			Id:   HoldoutDataID,
			Type: datadogV2.EXPERIMENTSANALYSISPLANWRITEV2REQUESTDATATYPE_ANALYSIS_PLANS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewExperimentsApi(apiClient)
	resp, r, err := api.UpdateHoldoutAnalysisPlan(ctx, HoldoutDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExperimentsApi.UpdateHoldoutAnalysisPlan`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ExperimentsApi.UpdateHoldoutAnalysisPlan`:\n%s\n", responseContent)
}
