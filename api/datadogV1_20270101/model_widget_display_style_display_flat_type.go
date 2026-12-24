// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetDisplayStyleDisplayFlatType Type discriminator.
type WidgetDisplayStyleDisplayFlatType string

// List of WidgetDisplayStyleDisplayFlatType.
const (
	WIDGETDISPLAYSTYLEDISPLAYFLATTYPE_FLAT WidgetDisplayStyleDisplayFlatType = "flat"
)

var allowedWidgetDisplayStyleDisplayFlatTypeEnumValues = []WidgetDisplayStyleDisplayFlatType{
	WIDGETDISPLAYSTYLEDISPLAYFLATTYPE_FLAT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetDisplayStyleDisplayFlatType) GetAllowedValues() []WidgetDisplayStyleDisplayFlatType {
	return allowedWidgetDisplayStyleDisplayFlatTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetDisplayStyleDisplayFlatType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetDisplayStyleDisplayFlatType(value)
	return nil
}

// NewWidgetDisplayStyleDisplayFlatTypeFromValue returns a pointer to a valid WidgetDisplayStyleDisplayFlatType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetDisplayStyleDisplayFlatTypeFromValue(v string) (*WidgetDisplayStyleDisplayFlatType, error) {
	ev := WidgetDisplayStyleDisplayFlatType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetDisplayStyleDisplayFlatType: valid values are %v", v, allowedWidgetDisplayStyleDisplayFlatTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetDisplayStyleDisplayFlatType) IsValid() bool {
	for _, existing := range allowedWidgetDisplayStyleDisplayFlatTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetDisplayStyleDisplayFlatType value.
func (v WidgetDisplayStyleDisplayFlatType) Ptr() *WidgetDisplayStyleDisplayFlatType {
	return &v
}
