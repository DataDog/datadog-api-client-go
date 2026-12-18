// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringRuleType Filtering rule resource type.
type MetricFilteringRuleType string

// List of MetricFilteringRuleType.
const (
	METRICFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES  MetricFilteringRuleType = "metric_agent_filtering_rules"
	METRICFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES MetricFilteringRuleType = "metric_server_filtering_rules"
)

var allowedMetricFilteringRuleTypeEnumValues = []MetricFilteringRuleType{
	METRICFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES,
	METRICFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricFilteringRuleType) GetAllowedValues() []MetricFilteringRuleType {
	return allowedMetricFilteringRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricFilteringRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricFilteringRuleType(value)
	return nil
}

// NewMetricFilteringRuleTypeFromValue returns a pointer to a valid MetricFilteringRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricFilteringRuleTypeFromValue(v string) (*MetricFilteringRuleType, error) {
	ev := MetricFilteringRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricFilteringRuleType: valid values are %v", v, allowedMetricFilteringRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricFilteringRuleType) IsValid() bool {
	for _, existing := range allowedMetricFilteringRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricFilteringRuleType value.
func (v MetricFilteringRuleType) Ptr() *MetricFilteringRuleType {
	return &v
}
