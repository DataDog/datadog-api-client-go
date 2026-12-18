// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringEntryType Agent filtering entry type.
type MetricAgentFilteringEntryType string

// List of MetricAgentFilteringEntryType.
const (
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_METRIC_NAMES        MetricAgentFilteringEntryType = "metric_agent_filtering_metric_names"
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_PREFIXES            MetricAgentFilteringEntryType = "metric_agent_filtering_prefixes"
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_EXCEPT_PREFIXES     MetricAgentFilteringEntryType = "metric_agent_filtering_except_prefixes"
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_EXCEPT_METRIC_NAMES MetricAgentFilteringEntryType = "metric_agent_filtering_except_metric_names"
)

var allowedMetricAgentFilteringEntryTypeEnumValues = []MetricAgentFilteringEntryType{
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_METRIC_NAMES,
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_PREFIXES,
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_EXCEPT_PREFIXES,
	METRICAGENTFILTERINGENTRYTYPE_METRIC_AGENT_FILTERING_EXCEPT_METRIC_NAMES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricAgentFilteringEntryType) GetAllowedValues() []MetricAgentFilteringEntryType {
	return allowedMetricAgentFilteringEntryTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricAgentFilteringEntryType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricAgentFilteringEntryType(value)
	return nil
}

// NewMetricAgentFilteringEntryTypeFromValue returns a pointer to a valid MetricAgentFilteringEntryType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricAgentFilteringEntryTypeFromValue(v string) (*MetricAgentFilteringEntryType, error) {
	ev := MetricAgentFilteringEntryType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricAgentFilteringEntryType: valid values are %v", v, allowedMetricAgentFilteringEntryTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricAgentFilteringEntryType) IsValid() bool {
	for _, existing := range allowedMetricAgentFilteringEntryTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricAgentFilteringEntryType value.
func (v MetricAgentFilteringEntryType) Ptr() *MetricAgentFilteringEntryType {
	return &v
}
