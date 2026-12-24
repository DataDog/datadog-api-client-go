// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetAggregator Widget Aggregator.
type WidgetAggregator string

// List of WidgetAggregator.
const (
	WIDGETAGGREGATOR_MIN          WidgetAggregator = "min"
	WIDGETAGGREGATOR_AVG          WidgetAggregator = "avg"
	WIDGETAGGREGATOR_SUM          WidgetAggregator = "sum"
	WIDGETAGGREGATOR_MAX          WidgetAggregator = "max"
	WIDGETAGGREGATOR_LAST         WidgetAggregator = "last"
	WIDGETAGGREGATOR_AREA         WidgetAggregator = "area"
	WIDGETAGGREGATOR_L2NORM       WidgetAggregator = "l2norm"
	WIDGETAGGREGATOR_PERCENTILE   WidgetAggregator = "percentile"
	WIDGETAGGREGATOR_STDDEV       WidgetAggregator = "stddev"
	WIDGETAGGREGATOR_COUNT_UNIQUE WidgetAggregator = "count_unique"
)

var allowedWidgetAggregatorEnumValues = []WidgetAggregator{
	WIDGETAGGREGATOR_MIN,
	WIDGETAGGREGATOR_AVG,
	WIDGETAGGREGATOR_SUM,
	WIDGETAGGREGATOR_MAX,
	WIDGETAGGREGATOR_LAST,
	WIDGETAGGREGATOR_AREA,
	WIDGETAGGREGATOR_L2NORM,
	WIDGETAGGREGATOR_PERCENTILE,
	WIDGETAGGREGATOR_STDDEV,
	WIDGETAGGREGATOR_COUNT_UNIQUE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetAggregator) GetAllowedValues() []WidgetAggregator {
	return allowedWidgetAggregatorEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetAggregator) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetAggregator(value)
	return nil
}

// NewWidgetAggregatorFromValue returns a pointer to a valid WidgetAggregator
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetAggregatorFromValue(v string) (*WidgetAggregator, error) {
	ev := WidgetAggregator(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetAggregator: valid values are %v", v, allowedWidgetAggregatorEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetAggregator) IsValid() bool {
	for _, existing := range allowedWidgetAggregatorEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetAggregator value.
func (v WidgetAggregator) Ptr() *WidgetAggregator {
	return &v
}
