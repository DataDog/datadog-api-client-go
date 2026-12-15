// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleType Tag aggregation rule resource type.
type MetricTagAggregationRuleType string

// List of MetricTagAggregationRuleType.
const (
	METRICTAGAGGREGATIONRULETYPE_METRIC_TAG_AGGREGATION_RULES MetricTagAggregationRuleType = "metric_tag_aggregation_rules"
)

var allowedMetricTagAggregationRuleTypeEnumValues = []MetricTagAggregationRuleType{
	METRICTAGAGGREGATIONRULETYPE_METRIC_TAG_AGGREGATION_RULES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricTagAggregationRuleType) GetAllowedValues() []MetricTagAggregationRuleType {
	return allowedMetricTagAggregationRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricTagAggregationRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricTagAggregationRuleType(value)
	return nil
}

// NewMetricTagAggregationRuleTypeFromValue returns a pointer to a valid MetricTagAggregationRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricTagAggregationRuleTypeFromValue(v string) (*MetricTagAggregationRuleType, error) {
	ev := MetricTagAggregationRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricTagAggregationRuleType: valid values are %v", v, allowedMetricTagAggregationRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricTagAggregationRuleType) IsValid() bool {
	for _, existing := range allowedMetricTagAggregationRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricTagAggregationRuleType value.
func (v MetricTagAggregationRuleType) Ptr() *MetricTagAggregationRuleType {
	return &v
}
