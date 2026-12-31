// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridColorSourceCustom Custom color source discriminator for heatgrids.
type HeatgridColorSourceCustom string

// List of HeatgridColorSourceCustom.
const (
	HEATGRIDCOLORSOURCECUSTOM_CUSTOM HeatgridColorSourceCustom = "custom"
)

var allowedHeatgridColorSourceCustomEnumValues = []HeatgridColorSourceCustom{
	HEATGRIDCOLORSOURCECUSTOM_CUSTOM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *HeatgridColorSourceCustom) GetAllowedValues() []HeatgridColorSourceCustom {
	return allowedHeatgridColorSourceCustomEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *HeatgridColorSourceCustom) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = HeatgridColorSourceCustom(value)
	return nil
}

// NewHeatgridColorSourceCustomFromValue returns a pointer to a valid HeatgridColorSourceCustom
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewHeatgridColorSourceCustomFromValue(v string) (*HeatgridColorSourceCustom, error) {
	ev := HeatgridColorSourceCustom(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for HeatgridColorSourceCustom: valid values are %v", v, allowedHeatgridColorSourceCustomEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v HeatgridColorSourceCustom) IsValid() bool {
	for _, existing := range allowedHeatgridColorSourceCustomEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to HeatgridColorSourceCustom value.
func (v HeatgridColorSourceCustom) Ptr() *HeatgridColorSourceCustom {
	return &v
}
