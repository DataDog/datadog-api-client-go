// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringEntrySort Sort order of a filtering entry list. Prefix with `-` for descending order.
type MetricFilteringEntrySort string

// List of MetricFilteringEntrySort.
const (
	METRICFILTERINGENTRYSORT_VALUE_ASCENDING              MetricFilteringEntrySort = "value"
	METRICFILTERINGENTRYSORT_VALUE_DESCENDING             MetricFilteringEntrySort = "-value"
	METRICFILTERINGENTRYSORT_UPDATED_TIMESTAMP_ASCENDING  MetricFilteringEntrySort = "updated_timestamp"
	METRICFILTERINGENTRYSORT_UPDATED_TIMESTAMP_DESCENDING MetricFilteringEntrySort = "-updated_timestamp"
)

var allowedMetricFilteringEntrySortEnumValues = []MetricFilteringEntrySort{
	METRICFILTERINGENTRYSORT_VALUE_ASCENDING,
	METRICFILTERINGENTRYSORT_VALUE_DESCENDING,
	METRICFILTERINGENTRYSORT_UPDATED_TIMESTAMP_ASCENDING,
	METRICFILTERINGENTRYSORT_UPDATED_TIMESTAMP_DESCENDING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricFilteringEntrySort) GetAllowedValues() []MetricFilteringEntrySort {
	return allowedMetricFilteringEntrySortEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricFilteringEntrySort) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricFilteringEntrySort(value)
	return nil
}

// NewMetricFilteringEntrySortFromValue returns a pointer to a valid MetricFilteringEntrySort
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricFilteringEntrySortFromValue(v string) (*MetricFilteringEntrySort, error) {
	ev := MetricFilteringEntrySort(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricFilteringEntrySort: valid values are %v", v, allowedMetricFilteringEntrySortEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricFilteringEntrySort) IsValid() bool {
	for _, existing := range allowedMetricFilteringEntrySortEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricFilteringEntrySort value.
func (v MetricFilteringEntrySort) Ptr() *MetricFilteringEntrySort {
	return &v
}
