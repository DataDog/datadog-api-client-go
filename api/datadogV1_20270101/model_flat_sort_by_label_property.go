// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FlatSortByLabelProperty Flat Sort By Label Property.
type FlatSortByLabelProperty string

// List of FlatSortByLabelProperty.
const (
	FLATSORTBYLABELPROPERTY_LABEL FlatSortByLabelProperty = "label"
)

var allowedFlatSortByLabelPropertyEnumValues = []FlatSortByLabelProperty{
	FLATSORTBYLABELPROPERTY_LABEL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FlatSortByLabelProperty) GetAllowedValues() []FlatSortByLabelProperty {
	return allowedFlatSortByLabelPropertyEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FlatSortByLabelProperty) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FlatSortByLabelProperty(value)
	return nil
}

// NewFlatSortByLabelPropertyFromValue returns a pointer to a valid FlatSortByLabelProperty
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFlatSortByLabelPropertyFromValue(v string) (*FlatSortByLabelProperty, error) {
	ev := FlatSortByLabelProperty(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FlatSortByLabelProperty: valid values are %v", v, allowedFlatSortByLabelPropertyEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FlatSortByLabelProperty) IsValid() bool {
	for _, existing := range allowedFlatSortByLabelPropertyEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FlatSortByLabelProperty value.
func (v FlatSortByLabelProperty) Ptr() *FlatSortByLabelProperty {
	return &v
}
