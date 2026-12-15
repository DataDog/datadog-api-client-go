// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesAggregation Aggregation operation to compute.
type RUMTimeseriesAggregation string

// List of RUMTimeseriesAggregation.
const (
	RUMTIMESERIESAGGREGATION_MIN RUMTimeseriesAggregation = "min"
	RUMTIMESERIESAGGREGATION_MAX RUMTimeseriesAggregation = "max"
	RUMTIMESERIESAGGREGATION_AVG RUMTimeseriesAggregation = "avg"
	RUMTIMESERIESAGGREGATION_SUM RUMTimeseriesAggregation = "sum"
)

var allowedRUMTimeseriesAggregationEnumValues = []RUMTimeseriesAggregation{
	RUMTIMESERIESAGGREGATION_MIN,
	RUMTIMESERIESAGGREGATION_MAX,
	RUMTIMESERIESAGGREGATION_AVG,
	RUMTIMESERIESAGGREGATION_SUM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMTimeseriesAggregation) GetAllowedValues() []RUMTimeseriesAggregation {
	return allowedRUMTimeseriesAggregationEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMTimeseriesAggregation) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMTimeseriesAggregation(value)
	return nil
}

// NewRUMTimeseriesAggregationFromValue returns a pointer to a valid RUMTimeseriesAggregation
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMTimeseriesAggregationFromValue(v string) (*RUMTimeseriesAggregation, error) {
	ev := RUMTimeseriesAggregation(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMTimeseriesAggregation: valid values are %v", v, allowedRUMTimeseriesAggregationEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMTimeseriesAggregation) IsValid() bool {
	for _, existing := range allowedRUMTimeseriesAggregationEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMTimeseriesAggregation value.
func (v RUMTimeseriesAggregation) Ptr() *RUMTimeseriesAggregation {
	return &v
}
