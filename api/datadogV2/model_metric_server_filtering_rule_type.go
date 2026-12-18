// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringRuleType Server filtering rule resource type.
type MetricServerFilteringRuleType string

// List of MetricServerFilteringRuleType.
const (
	METRICSERVERFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES MetricServerFilteringRuleType = "metric_server_filtering_rules"
)

var allowedMetricServerFilteringRuleTypeEnumValues = []MetricServerFilteringRuleType{
	METRICSERVERFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricServerFilteringRuleType) GetAllowedValues() []MetricServerFilteringRuleType {
	return allowedMetricServerFilteringRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricServerFilteringRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricServerFilteringRuleType(value)
	return nil
}

// NewMetricServerFilteringRuleTypeFromValue returns a pointer to a valid MetricServerFilteringRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricServerFilteringRuleTypeFromValue(v string) (*MetricServerFilteringRuleType, error) {
	ev := MetricServerFilteringRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricServerFilteringRuleType: valid values are %v", v, allowedMetricServerFilteringRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricServerFilteringRuleType) IsValid() bool {
	for _, existing := range allowedMetricServerFilteringRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricServerFilteringRuleType value.
func (v MetricServerFilteringRuleType) Ptr() *MetricServerFilteringRuleType {
	return &v
}
