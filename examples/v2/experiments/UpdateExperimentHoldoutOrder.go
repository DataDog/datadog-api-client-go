// Update experiment holdout evaluation order returns "OK" response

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
	// there is a valid "configured_experiment" in the system
	ConfiguredExperimentDataID := uuid.MustParse(os.Getenv("CONFIGURED_EXPERIMENT_DATA_ID"))

	// there is a valid "holdout_with_experiment" in the system
	HoldoutWithExperimentDataID := uuid.MustParse(os.Getenv("HOLDOUT_WITH_EXPERIMENT_DATA_ID"))

	body := datadogV2.ExperimentsUpdateExperimentHoldoutOrderV2Request{
		Data: datadogV2.ExperimentsUpdateExperimentHoldoutOrderV2RequestData{
			Attributes: datadogV2.ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes{
				HoldoutIds: []uuid.UUID{
					HoldoutWithExperimentDataID,
				},
			},
			Type: datadogV2.EXPERIMENTSEXPERIMENTHOLDOUTORDERV2DTODATATYPE_EXPERIMENT_HOLDOUT_ORDERS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewExperimentsApi(apiClient)
	resp, r, err := api.UpdateExperimentHoldoutOrder(ctx, ConfiguredExperimentDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExperimentsApi.UpdateExperimentHoldoutOrder`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ExperimentsApi.UpdateExperimentHoldoutOrder`:\n%s\n", responseContent)
}
