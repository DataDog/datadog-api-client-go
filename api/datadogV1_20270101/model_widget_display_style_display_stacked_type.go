// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetDisplayStyleDisplayStackedType Type discriminator.
type WidgetDisplayStyleDisplayStackedType string

// List of WidgetDisplayStyleDisplayStackedType.
const (
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDTYPE_STACKED WidgetDisplayStyleDisplayStackedType = "stacked"
)

var allowedWidgetDisplayStyleDisplayStackedTypeEnumValues = []WidgetDisplayStyleDisplayStackedType{
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDTYPE_STACKED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetDisplayStyleDisplayStackedType) GetAllowedValues() []WidgetDisplayStyleDisplayStackedType {
	return allowedWidgetDisplayStyleDisplayStackedTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetDisplayStyleDisplayStackedType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetDisplayStyleDisplayStackedType(value)
	return nil
}

// NewWidgetDisplayStyleDisplayStackedTypeFromValue returns a pointer to a valid WidgetDisplayStyleDisplayStackedType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetDisplayStyleDisplayStackedTypeFromValue(v string) (*WidgetDisplayStyleDisplayStackedType, error) {
	ev := WidgetDisplayStyleDisplayStackedType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetDisplayStyleDisplayStackedType: valid values are %v", v, allowedWidgetDisplayStyleDisplayStackedTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetDisplayStyleDisplayStackedType) IsValid() bool {
	for _, existing := range allowedWidgetDisplayStyleDisplayStackedTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetDisplayStyleDisplayStackedType value.
func (v WidgetDisplayStyleDisplayStackedType) Ptr() *WidgetDisplayStyleDisplayStackedType {
	return &v
}
