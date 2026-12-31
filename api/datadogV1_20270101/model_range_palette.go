// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RangePalette Range Palette.
type RangePalette string

// List of RangePalette.
const (
	RANGEPALETTE_TRANSPARENT_TO_GREEN        RangePalette = "transparent_to_green"
	RANGEPALETTE_TRANSPARENT_TO_ORANGE       RangePalette = "transparent_to_orange"
	RANGEPALETTE_TRANSPARENT_TO_RED          RangePalette = "transparent_to_red"
	RANGEPALETTE_TRANSPARENT_TO_BLUE         RangePalette = "transparent_to_blue"
	RANGEPALETTE_RED_TRANSPARENT_GREEN       RangePalette = "red_transparent_green"
	RANGEPALETTE_RED_TRANSPARENT_BLUE        RangePalette = "red_transparent_blue"
	RANGEPALETTE_VIVID_TRANSPARENT_TO_GREEN  RangePalette = "vivid_transparent_to_green"
	RANGEPALETTE_VIVID_TRANSPARENT_TO_ORANGE RangePalette = "vivid_transparent_to_orange"
	RANGEPALETTE_VIVID_TRANSPARENT_TO_RED    RangePalette = "vivid_transparent_to_red"
	RANGEPALETTE_VIVID_TRANSPARENT_TO_BLUE   RangePalette = "vivid_transparent_to_blue"
	RANGEPALETTE_VIVID_RED_TRANSPARENT_GREEN RangePalette = "vivid_red_transparent_green"
	RANGEPALETTE_VIVID_RED_TRANSPARENT_BLUE  RangePalette = "vivid_red_transparent_blue"
)

var allowedRangePaletteEnumValues = []RangePalette{
	RANGEPALETTE_TRANSPARENT_TO_GREEN,
	RANGEPALETTE_TRANSPARENT_TO_ORANGE,
	RANGEPALETTE_TRANSPARENT_TO_RED,
	RANGEPALETTE_TRANSPARENT_TO_BLUE,
	RANGEPALETTE_RED_TRANSPARENT_GREEN,
	RANGEPALETTE_RED_TRANSPARENT_BLUE,
	RANGEPALETTE_VIVID_TRANSPARENT_TO_GREEN,
	RANGEPALETTE_VIVID_TRANSPARENT_TO_ORANGE,
	RANGEPALETTE_VIVID_TRANSPARENT_TO_RED,
	RANGEPALETTE_VIVID_TRANSPARENT_TO_BLUE,
	RANGEPALETTE_VIVID_RED_TRANSPARENT_GREEN,
	RANGEPALETTE_VIVID_RED_TRANSPARENT_BLUE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RangePalette) GetAllowedValues() []RangePalette {
	return allowedRangePaletteEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RangePalette) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RangePalette(value)
	return nil
}

// NewRangePaletteFromValue returns a pointer to a valid RangePalette
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRangePaletteFromValue(v string) (*RangePalette, error) {
	ev := RangePalette(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RangePalette: valid values are %v", v, allowedRangePaletteEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RangePalette) IsValid() bool {
	for _, existing := range allowedRangePaletteEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RangePalette value.
func (v RangePalette) Ptr() *RangePalette {
	return &v
}
