// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesAggregateType JSON:API resource type for RUM session timeseries aggregations.
type RUMTimeseriesAggregateType string

// List of RUMTimeseriesAggregateType.
const (
	RUMTIMESERIESAGGREGATETYPE_TIMESERIES_AGGREGATE RUMTimeseriesAggregateType = "timeseries_aggregate"
)

var allowedRUMTimeseriesAggregateTypeEnumValues = []RUMTimeseriesAggregateType{
	RUMTIMESERIESAGGREGATETYPE_TIMESERIES_AGGREGATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMTimeseriesAggregateType) GetAllowedValues() []RUMTimeseriesAggregateType {
	return allowedRUMTimeseriesAggregateTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMTimeseriesAggregateType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMTimeseriesAggregateType(value)
	return nil
}

// NewRUMTimeseriesAggregateTypeFromValue returns a pointer to a valid RUMTimeseriesAggregateType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMTimeseriesAggregateTypeFromValue(v string) (*RUMTimeseriesAggregateType, error) {
	ev := RUMTimeseriesAggregateType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMTimeseriesAggregateType: valid values are %v", v, allowedRUMTimeseriesAggregateTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMTimeseriesAggregateType) IsValid() bool {
	for _, existing := range allowedRUMTimeseriesAggregateTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMTimeseriesAggregateType value.
func (v RUMTimeseriesAggregateType) Ptr() *RUMTimeseriesAggregateType {
	return &v
}
