// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesType JSON:API resource type for RUM session timeseries.
type RUMTimeseriesType string

// List of RUMTimeseriesType.
const (
	RUMTIMESERIESTYPE_TIMESERIES RUMTimeseriesType = "timeseries"
)

var allowedRUMTimeseriesTypeEnumValues = []RUMTimeseriesType{
	RUMTIMESERIESTYPE_TIMESERIES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMTimeseriesType) GetAllowedValues() []RUMTimeseriesType {
	return allowedRUMTimeseriesTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMTimeseriesType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMTimeseriesType(value)
	return nil
}

// NewRUMTimeseriesTypeFromValue returns a pointer to a valid RUMTimeseriesType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMTimeseriesTypeFromValue(v string) (*RUMTimeseriesType, error) {
	ev := RUMTimeseriesType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMTimeseriesType: valid values are %v", v, allowedRUMTimeseriesTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMTimeseriesType) IsValid() bool {
	for _, existing := range allowedRUMTimeseriesTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMTimeseriesType value.
func (v RUMTimeseriesType) Ptr() *RUMTimeseriesType {
	return &v
}
