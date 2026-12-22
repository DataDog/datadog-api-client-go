// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringRuleType Agent filtering rule resource type.
type MetricAgentFilteringRuleType string

// List of MetricAgentFilteringRuleType.
const (
	METRICAGENTFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES MetricAgentFilteringRuleType = "metric_agent_filtering_rules"
)

var allowedMetricAgentFilteringRuleTypeEnumValues = []MetricAgentFilteringRuleType{
	METRICAGENTFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricAgentFilteringRuleType) GetAllowedValues() []MetricAgentFilteringRuleType {
	return allowedMetricAgentFilteringRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricAgentFilteringRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricAgentFilteringRuleType(value)
	return nil
}

// NewMetricAgentFilteringRuleTypeFromValue returns a pointer to a valid MetricAgentFilteringRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricAgentFilteringRuleTypeFromValue(v string) (*MetricAgentFilteringRuleType, error) {
	ev := MetricAgentFilteringRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricAgentFilteringRuleType: valid values are %v", v, allowedMetricAgentFilteringRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricAgentFilteringRuleType) IsValid() bool {
	for _, existing := range allowedMetricAgentFilteringRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricAgentFilteringRuleType value.
func (v MetricAgentFilteringRuleType) Ptr() *MetricAgentFilteringRuleType {
	return &v
}
