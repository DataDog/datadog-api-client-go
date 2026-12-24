// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetLegendTypeAutomatic Automatic legend type discriminator.
type WidgetLegendTypeAutomatic string

// List of WidgetLegendTypeAutomatic.
const (
	WIDGETLEGENDTYPEAUTOMATIC_AUTOMATIC WidgetLegendTypeAutomatic = "automatic"
)

var allowedWidgetLegendTypeAutomaticEnumValues = []WidgetLegendTypeAutomatic{
	WIDGETLEGENDTYPEAUTOMATIC_AUTOMATIC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetLegendTypeAutomatic) GetAllowedValues() []WidgetLegendTypeAutomatic {
	return allowedWidgetLegendTypeAutomaticEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetLegendTypeAutomatic) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetLegendTypeAutomatic(value)
	return nil
}

// NewWidgetLegendTypeAutomaticFromValue returns a pointer to a valid WidgetLegendTypeAutomatic
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetLegendTypeAutomaticFromValue(v string) (*WidgetLegendTypeAutomatic, error) {
	ev := WidgetLegendTypeAutomatic(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetLegendTypeAutomatic: valid values are %v", v, allowedWidgetLegendTypeAutomaticEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetLegendTypeAutomatic) IsValid() bool {
	for _, existing := range allowedWidgetLegendTypeAutomaticEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetLegendTypeAutomatic value.
func (v WidgetLegendTypeAutomatic) Ptr() *WidgetLegendTypeAutomatic {
	return &v
}
