// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationEstimateType Tag aggregation estimate resource type.
type MetricTagAggregationEstimateType string

// List of MetricTagAggregationEstimateType.
const (
	METRICTAGAGGREGATIONESTIMATETYPE_METRIC_TAG_AGGREGATION_ESTIMATES MetricTagAggregationEstimateType = "metric_tag_aggregation_estimates"
)

var allowedMetricTagAggregationEstimateTypeEnumValues = []MetricTagAggregationEstimateType{
	METRICTAGAGGREGATIONESTIMATETYPE_METRIC_TAG_AGGREGATION_ESTIMATES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricTagAggregationEstimateType) GetAllowedValues() []MetricTagAggregationEstimateType {
	return allowedMetricTagAggregationEstimateTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricTagAggregationEstimateType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricTagAggregationEstimateType(value)
	return nil
}

// NewMetricTagAggregationEstimateTypeFromValue returns a pointer to a valid MetricTagAggregationEstimateType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricTagAggregationEstimateTypeFromValue(v string) (*MetricTagAggregationEstimateType, error) {
	ev := MetricTagAggregationEstimateType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricTagAggregationEstimateType: valid values are %v", v, allowedMetricTagAggregationEstimateTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricTagAggregationEstimateType) IsValid() bool {
	for _, existing := range allowedMetricTagAggregationEstimateTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricTagAggregationEstimateType value.
func (v MetricTagAggregationEstimateType) Ptr() *MetricTagAggregationEstimateType {
	return &v
}
