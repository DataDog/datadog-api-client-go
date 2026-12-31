// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FlatSortByValueProperty Flat Sort By Value Property.
type FlatSortByValueProperty string

// List of FlatSortByValueProperty.
const (
	FLATSORTBYVALUEPROPERTY_VALUE FlatSortByValueProperty = "value"
)

var allowedFlatSortByValuePropertyEnumValues = []FlatSortByValueProperty{
	FLATSORTBYVALUEPROPERTY_VALUE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FlatSortByValueProperty) GetAllowedValues() []FlatSortByValueProperty {
	return allowedFlatSortByValuePropertyEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FlatSortByValueProperty) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FlatSortByValueProperty(value)
	return nil
}

// NewFlatSortByValuePropertyFromValue returns a pointer to a valid FlatSortByValueProperty
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFlatSortByValuePropertyFromValue(v string) (*FlatSortByValueProperty, error) {
	ev := FlatSortByValueProperty(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FlatSortByValueProperty: valid values are %v", v, allowedFlatSortByValuePropertyEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FlatSortByValueProperty) IsValid() bool {
	for _, existing := range allowedFlatSortByValuePropertyEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FlatSortByValueProperty value.
func (v FlatSortByValueProperty) Ptr() *FlatSortByValueProperty {
	return &v
}
