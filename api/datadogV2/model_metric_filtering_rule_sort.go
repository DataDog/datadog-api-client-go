// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringRuleSort Sort order of a filtering rule list. Prefix with `-` for descending order.
type MetricFilteringRuleSort string

// List of MetricFilteringRuleSort.
const (
	METRICFILTERINGRULESORT_MODIFIED_AT_DESCENDING MetricFilteringRuleSort = "-modified_at"
	METRICFILTERINGRULESORT_MODIFIED_AT_ASCENDING  MetricFilteringRuleSort = "modified_at"
	METRICFILTERINGRULESORT_NAME_ASCENDING         MetricFilteringRuleSort = "name"
	METRICFILTERINGRULESORT_NAME_DESCENDING        MetricFilteringRuleSort = "-name"
)

var allowedMetricFilteringRuleSortEnumValues = []MetricFilteringRuleSort{
	METRICFILTERINGRULESORT_MODIFIED_AT_DESCENDING,
	METRICFILTERINGRULESORT_MODIFIED_AT_ASCENDING,
	METRICFILTERINGRULESORT_NAME_ASCENDING,
	METRICFILTERINGRULESORT_NAME_DESCENDING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricFilteringRuleSort) GetAllowedValues() []MetricFilteringRuleSort {
	return allowedMetricFilteringRuleSortEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricFilteringRuleSort) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricFilteringRuleSort(value)
	return nil
}

// NewMetricFilteringRuleSortFromValue returns a pointer to a valid MetricFilteringRuleSort
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricFilteringRuleSortFromValue(v string) (*MetricFilteringRuleSort, error) {
	ev := MetricFilteringRuleSort(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricFilteringRuleSort: valid values are %v", v, allowedMetricFilteringRuleSortEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricFilteringRuleSort) IsValid() bool {
	for _, existing := range allowedMetricFilteringRuleSortEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricFilteringRuleSort value.
func (v MetricFilteringRuleSort) Ptr() *MetricFilteringRuleSort {
	return &v
}
