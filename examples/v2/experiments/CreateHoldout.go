// Create a holdout returns "Created" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	// there is a valid "experiment_metric" in the system
	ExperimentMetricDataID := uuid.MustParse(os.Getenv("EXPERIMENT_METRIC_DATA_ID"))

	// there is a valid "experiment_subject_type" in the system
	ExperimentSubjectTypeDataID := uuid.MustParse(os.Getenv("EXPERIMENT_SUBJECT_TYPE_DATA_ID"))

	body := datadogV2.ExperimentsCreateHoldoutV2Request{
		Data: datadogV2.ExperimentsCreateHoldoutV2RequestData{
			Attributes: datadogV2.ExperimentsCreateHoldoutV2RequestDataAttributes{
				ExperimentsCreateManagedHoldoutV2RequestAttributes: &datadogV2.ExperimentsCreateManagedHoldoutV2RequestAttributes{
					AnalysisEnd:   time.Now().AddDate(0, 0, 14),
					AnalysisStart: time.Now().AddDate(0, 0, 7),
					DecisionMetrics: []datadogV2.ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems{
						{
							IsPrimary: true,
							MetricId:  ExperimentMetricDataID,
						},
					},
					ExperimentInclusionEnd:   time.Now().AddDate(0, 0, 7),
					ExperimentInclusionStart: time.Now().AddDate(0, 0, 1),
					HoldoutType:              datadogV2.EXPERIMENTSHOLDOUTFILTERTYPE_SELECTIVE,
					UsesDatadogFeatureFlags:  datadog.PtrBool(true),
					Name:                     "holdout-14bb9543f523edde",
					SubjectTypeId:            ExperimentSubjectTypeDataID,
					TrafficAllocation:        0.05,
				}},
			Type: datadogV2.EXPERIMENTSHOLDOUTV2DTODATATYPE_HOLDOUTS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewExperimentsApi(apiClient)
	resp, r, err := api.CreateHoldout(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExperimentsApi.CreateHoldout`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ExperimentsApi.CreateHoldout`:\n%s\n", responseContent)
}
