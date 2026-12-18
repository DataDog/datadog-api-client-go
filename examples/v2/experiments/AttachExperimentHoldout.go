// Attach a holdout to an experiment returns "The holdout was attached." response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	// there is a valid "configured_experiment" in the system
	ConfiguredExperimentDataID := uuid.MustParse(os.Getenv("CONFIGURED_EXPERIMENT_DATA_ID"))

	// there is a valid "holdout" in the system
	HoldoutDataID := uuid.MustParse(os.Getenv("HOLDOUT_DATA_ID"))

	body := datadogV2.ExperimentsAttachExperimentHoldoutV2Request{
		Data: datadogV2.ExperimentsAttachExperimentHoldoutV2RequestData{
			Id:   HoldoutDataID,
			Type: datadogV2.EXPERIMENTSEXPERIMENTHOLDOUTV2DTODATATYPE_EXPERIMENT_HOLDOUTS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewExperimentsApi(apiClient)
	r, err := api.AttachExperimentHoldout(ctx, ConfiguredExperimentDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExperimentsApi.AttachExperimentHoldout`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
