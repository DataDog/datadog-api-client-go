// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringEntryType Server filtering entry type.
type MetricServerFilteringEntryType string

// List of MetricServerFilteringEntryType.
const (
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_METRIC_NAMES        MetricServerFilteringEntryType = "metric_server_filtering_metric_names"
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_PREFIXES            MetricServerFilteringEntryType = "metric_server_filtering_prefixes"
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_EXCEPT_PREFIXES     MetricServerFilteringEntryType = "metric_server_filtering_except_prefixes"
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_EXCEPT_METRIC_NAMES MetricServerFilteringEntryType = "metric_server_filtering_except_metric_names"
)

var allowedMetricServerFilteringEntryTypeEnumValues = []MetricServerFilteringEntryType{
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_METRIC_NAMES,
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_PREFIXES,
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_EXCEPT_PREFIXES,
	METRICSERVERFILTERINGENTRYTYPE_METRIC_SERVER_FILTERING_EXCEPT_METRIC_NAMES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricServerFilteringEntryType) GetAllowedValues() []MetricServerFilteringEntryType {
	return allowedMetricServerFilteringEntryTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricServerFilteringEntryType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricServerFilteringEntryType(value)
	return nil
}

// NewMetricServerFilteringEntryTypeFromValue returns a pointer to a valid MetricServerFilteringEntryType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricServerFilteringEntryTypeFromValue(v string) (*MetricServerFilteringEntryType, error) {
	ev := MetricServerFilteringEntryType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricServerFilteringEntryType: valid values are %v", v, allowedMetricServerFilteringEntryTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricServerFilteringEntryType) IsValid() bool {
	for _, existing := range allowedMetricServerFilteringEntryTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricServerFilteringEntryType value.
func (v MetricServerFilteringEntryType) Ptr() *MetricServerFilteringEntryType {
	return &v
}
