// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DisplayMode Determine which numeric value to display
// Absolute: the raw count of sessions as an integer
// Percentage: The fraction of sessions relative to the first window in a cohort
type DisplayMode string

// List of DisplayMode.
const (
	DISPLAYMODE_PERCENTAGE DisplayMode = "percentage"
	DISPLAYMODE_ABSOLUTE   DisplayMode = "absolute"
)

var allowedDisplayModeEnumValues = []DisplayMode{
	DISPLAYMODE_PERCENTAGE,
	DISPLAYMODE_ABSOLUTE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DisplayMode) GetAllowedValues() []DisplayMode {
	return allowedDisplayModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DisplayMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DisplayMode(value)
	return nil
}

// NewDisplayModeFromValue returns a pointer to a valid DisplayMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDisplayModeFromValue(v string) (*DisplayMode, error) {
	ev := DisplayMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DisplayMode: valid values are %v", v, allowedDisplayModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DisplayMode) IsValid() bool {
	for _, existing := range allowedDisplayModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DisplayMode value.
func (v DisplayMode) Ptr() *DisplayMode {
	return &v
}
