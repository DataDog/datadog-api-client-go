// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesName Name of the RUM session timeseries.
type RUMTimeseriesName string

// List of RUMTimeseriesName.
const (
	RUMTIMESERIESNAME_CPU    RUMTimeseriesName = "cpu"
	RUMTIMESERIESNAME_MEMORY RUMTimeseriesName = "memory"
)

var allowedRUMTimeseriesNameEnumValues = []RUMTimeseriesName{
	RUMTIMESERIESNAME_CPU,
	RUMTIMESERIESNAME_MEMORY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMTimeseriesName) GetAllowedValues() []RUMTimeseriesName {
	return allowedRUMTimeseriesNameEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMTimeseriesName) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMTimeseriesName(value)
	return nil
}

// NewRUMTimeseriesNameFromValue returns a pointer to a valid RUMTimeseriesName
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMTimeseriesNameFromValue(v string) (*RUMTimeseriesName, error) {
	ev := RUMTimeseriesName(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMTimeseriesName: valid values are %v", v, allowedRUMTimeseriesNameEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMTimeseriesName) IsValid() bool {
	for _, existing := range allowedRUMTimeseriesNameEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMTimeseriesName value.
func (v RUMTimeseriesName) Ptr() *RUMTimeseriesName {
	return &v
}
