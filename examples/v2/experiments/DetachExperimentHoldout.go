// Detach a holdout from an experiment returns "The holdout was detached." response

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

	// there is a valid "holdout_with_experiment" in the system
	HoldoutWithExperimentDataID := uuid.MustParse(os.Getenv("HOLDOUT_WITH_EXPERIMENT_DATA_ID"))

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewExperimentsApi(apiClient)
	r, err := api.DetachExperimentHoldout(ctx, ConfiguredExperimentDataID, HoldoutWithExperimentDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExperimentsApi.DetachExperimentHoldout`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
