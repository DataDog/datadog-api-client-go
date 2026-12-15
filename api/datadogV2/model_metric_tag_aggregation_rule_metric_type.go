// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleMetricType Tag aggregation rule metric resource type.
type MetricTagAggregationRuleMetricType string

// List of MetricTagAggregationRuleMetricType.
const (
	METRICTAGAGGREGATIONRULEMETRICTYPE_METRIC_TAG_AGGREGATION_RULE_METRICS MetricTagAggregationRuleMetricType = "metric_tag_aggregation_rule_metrics"
)

var allowedMetricTagAggregationRuleMetricTypeEnumValues = []MetricTagAggregationRuleMetricType{
	METRICTAGAGGREGATIONRULEMETRICTYPE_METRIC_TAG_AGGREGATION_RULE_METRICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricTagAggregationRuleMetricType) GetAllowedValues() []MetricTagAggregationRuleMetricType {
	return allowedMetricTagAggregationRuleMetricTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricTagAggregationRuleMetricType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricTagAggregationRuleMetricType(value)
	return nil
}

// NewMetricTagAggregationRuleMetricTypeFromValue returns a pointer to a valid MetricTagAggregationRuleMetricType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricTagAggregationRuleMetricTypeFromValue(v string) (*MetricTagAggregationRuleMetricType, error) {
	ev := MetricTagAggregationRuleMetricType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricTagAggregationRuleMetricType: valid values are %v", v, allowedMetricTagAggregationRuleMetricTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricTagAggregationRuleMetricType) IsValid() bool {
	for _, existing := range allowedMetricTagAggregationRuleMetricTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricTagAggregationRuleMetricType value.
func (v MetricTagAggregationRuleMetricType) Ptr() *MetricTagAggregationRuleMetricType {
	return &v
}
