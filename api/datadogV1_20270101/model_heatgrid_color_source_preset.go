// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridColorSourcePreset Preset color source discriminator for heatgrids.
type HeatgridColorSourcePreset string

// List of HeatgridColorSourcePreset.
const (
	HEATGRIDCOLORSOURCEPRESET_PRESET HeatgridColorSourcePreset = "preset"
)

var allowedHeatgridColorSourcePresetEnumValues = []HeatgridColorSourcePreset{
	HEATGRIDCOLORSOURCEPRESET_PRESET,
}

// GetAllowedValues reeturns the list of possible values.
func (v *HeatgridColorSourcePreset) GetAllowedValues() []HeatgridColorSourcePreset {
	return allowedHeatgridColorSourcePresetEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *HeatgridColorSourcePreset) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = HeatgridColorSourcePreset(value)
	return nil
}

// NewHeatgridColorSourcePresetFromValue returns a pointer to a valid HeatgridColorSourcePreset
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewHeatgridColorSourcePresetFromValue(v string) (*HeatgridColorSourcePreset, error) {
	ev := HeatgridColorSourcePreset(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for HeatgridColorSourcePreset: valid values are %v", v, allowedHeatgridColorSourcePresetEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v HeatgridColorSourcePreset) IsValid() bool {
	for _, existing := range allowedHeatgridColorSourcePresetEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to HeatgridColorSourcePreset value.
func (v HeatgridColorSourcePreset) Ptr() *HeatgridColorSourcePreset {
	return &v
}
