// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ThresholdPaletteWithCustomEnum Threshold Palette With Custom Enum.
type ThresholdPaletteWithCustomEnum string

// List of ThresholdPaletteWithCustomEnum.
const (
	THRESHOLDPALETTEWITHCUSTOMENUM_CUSTOM_BG    ThresholdPaletteWithCustomEnum = "custom_bg"
	THRESHOLDPALETTEWITHCUSTOMENUM_CUSTOM_TEXT  ThresholdPaletteWithCustomEnum = "custom_text"
	THRESHOLDPALETTEWITHCUSTOMENUM_CUSTOM_IMAGE ThresholdPaletteWithCustomEnum = "custom_image"
)

var allowedThresholdPaletteWithCustomEnumEnumValues = []ThresholdPaletteWithCustomEnum{
	THRESHOLDPALETTEWITHCUSTOMENUM_CUSTOM_BG,
	THRESHOLDPALETTEWITHCUSTOMENUM_CUSTOM_TEXT,
	THRESHOLDPALETTEWITHCUSTOMENUM_CUSTOM_IMAGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ThresholdPaletteWithCustomEnum) GetAllowedValues() []ThresholdPaletteWithCustomEnum {
	return allowedThresholdPaletteWithCustomEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ThresholdPaletteWithCustomEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ThresholdPaletteWithCustomEnum(value)
	return nil
}

// NewThresholdPaletteWithCustomEnumFromValue returns a pointer to a valid ThresholdPaletteWithCustomEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewThresholdPaletteWithCustomEnumFromValue(v string) (*ThresholdPaletteWithCustomEnum, error) {
	ev := ThresholdPaletteWithCustomEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ThresholdPaletteWithCustomEnum: valid values are %v", v, allowedThresholdPaletteWithCustomEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ThresholdPaletteWithCustomEnum) IsValid() bool {
	for _, existing := range allowedThresholdPaletteWithCustomEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ThresholdPaletteWithCustomEnum value.
func (v ThresholdPaletteWithCustomEnum) Ptr() *ThresholdPaletteWithCustomEnum {
	return &v
}
