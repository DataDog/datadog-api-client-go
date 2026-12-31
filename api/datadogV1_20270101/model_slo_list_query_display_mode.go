// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SloListQueryDisplayMode Slo List Query Display Mode.
type SloListQueryDisplayMode string

// List of SloListQueryDisplayMode.
const (
	SLOLISTQUERYDISPLAYMODE_NUMERIC SloListQueryDisplayMode = "numeric"
	SLOLISTQUERYDISPLAYMODE_ICONS   SloListQueryDisplayMode = "icons"
)

var allowedSloListQueryDisplayModeEnumValues = []SloListQueryDisplayMode{
	SLOLISTQUERYDISPLAYMODE_NUMERIC,
	SLOLISTQUERYDISPLAYMODE_ICONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SloListQueryDisplayMode) GetAllowedValues() []SloListQueryDisplayMode {
	return allowedSloListQueryDisplayModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SloListQueryDisplayMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SloListQueryDisplayMode(value)
	return nil
}

// NewSloListQueryDisplayModeFromValue returns a pointer to a valid SloListQueryDisplayMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSloListQueryDisplayModeFromValue(v string) (*SloListQueryDisplayMode, error) {
	ev := SloListQueryDisplayMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SloListQueryDisplayMode: valid values are %v", v, allowedSloListQueryDisplayModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SloListQueryDisplayMode) IsValid() bool {
	for _, existing := range allowedSloListQueryDisplayModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SloListQueryDisplayMode value.
func (v SloListQueryDisplayMode) Ptr() *SloListQueryDisplayMode {
	return &v
}
