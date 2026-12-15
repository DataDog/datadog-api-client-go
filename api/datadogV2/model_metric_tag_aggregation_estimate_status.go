// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationEstimateStatus Why an estimate was or wasn't computed. Only `ok` carries cardinalities.
// - `unsupported_metric_type`: Agent-side tag aggregation only applies to distributions and rates.
// - `no_tag_configuration`: the metric has no tag configuration, or an empty exclude list, so there is nothing to aggregate away.
// - `recently_configured`: the tag configuration changed inside the estimation window.
// - `no_ingested_volume`: the metric reported no Ingested cardinality over the last hour.
// - `no_cardinality_data`: the estimator had no data for the metric over the estimation window.
// - `metric_not_found`: the metric doesn't exist.
// - `error`: the estimate failed or didn't finish in time; retrying may succeed.
type MetricTagAggregationEstimateStatus string

// List of MetricTagAggregationEstimateStatus.
const (
	METRICTAGAGGREGATIONESTIMATESTATUS_OK                      MetricTagAggregationEstimateStatus = "ok"
	METRICTAGAGGREGATIONESTIMATESTATUS_UNSUPPORTED_METRIC_TYPE MetricTagAggregationEstimateStatus = "unsupported_metric_type"
	METRICTAGAGGREGATIONESTIMATESTATUS_NO_TAG_CONFIGURATION    MetricTagAggregationEstimateStatus = "no_tag_configuration"
	METRICTAGAGGREGATIONESTIMATESTATUS_RECENTLY_CONFIGURED     MetricTagAggregationEstimateStatus = "recently_configured"
	METRICTAGAGGREGATIONESTIMATESTATUS_NO_INGESTED_VOLUME      MetricTagAggregationEstimateStatus = "no_ingested_volume"
	METRICTAGAGGREGATIONESTIMATESTATUS_NO_CARDINALITY_DATA     MetricTagAggregationEstimateStatus = "no_cardinality_data"
	METRICTAGAGGREGATIONESTIMATESTATUS_METRIC_NOT_FOUND        MetricTagAggregationEstimateStatus = "metric_not_found"
	METRICTAGAGGREGATIONESTIMATESTATUS_ERROR                   MetricTagAggregationEstimateStatus = "error"
)

var allowedMetricTagAggregationEstimateStatusEnumValues = []MetricTagAggregationEstimateStatus{
	METRICTAGAGGREGATIONESTIMATESTATUS_OK,
	METRICTAGAGGREGATIONESTIMATESTATUS_UNSUPPORTED_METRIC_TYPE,
	METRICTAGAGGREGATIONESTIMATESTATUS_NO_TAG_CONFIGURATION,
	METRICTAGAGGREGATIONESTIMATESTATUS_RECENTLY_CONFIGURED,
	METRICTAGAGGREGATIONESTIMATESTATUS_NO_INGESTED_VOLUME,
	METRICTAGAGGREGATIONESTIMATESTATUS_NO_CARDINALITY_DATA,
	METRICTAGAGGREGATIONESTIMATESTATUS_METRIC_NOT_FOUND,
	METRICTAGAGGREGATIONESTIMATESTATUS_ERROR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricTagAggregationEstimateStatus) GetAllowedValues() []MetricTagAggregationEstimateStatus {
	return allowedMetricTagAggregationEstimateStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricTagAggregationEstimateStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricTagAggregationEstimateStatus(value)
	return nil
}

// NewMetricTagAggregationEstimateStatusFromValue returns a pointer to a valid MetricTagAggregationEstimateStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricTagAggregationEstimateStatusFromValue(v string) (*MetricTagAggregationEstimateStatus, error) {
	ev := MetricTagAggregationEstimateStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricTagAggregationEstimateStatus: valid values are %v", v, allowedMetricTagAggregationEstimateStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricTagAggregationEstimateStatus) IsValid() bool {
	for _, existing := range allowedMetricTagAggregationEstimateStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricTagAggregationEstimateStatus value.
func (v MetricTagAggregationEstimateStatus) Ptr() *MetricTagAggregationEstimateStatus {
	return &v
}
