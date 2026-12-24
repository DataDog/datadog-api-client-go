// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatchContainsType Type discriminator.
type TextMatchContainsType string

// List of TextMatchContainsType.
const (
	TEXTMATCHCONTAINSTYPE_CONTAINS TextMatchContainsType = "contains"
)

var allowedTextMatchContainsTypeEnumValues = []TextMatchContainsType{
	TEXTMATCHCONTAINSTYPE_CONTAINS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextMatchContainsType) GetAllowedValues() []TextMatchContainsType {
	return allowedTextMatchContainsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextMatchContainsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextMatchContainsType(value)
	return nil
}

// NewTextMatchContainsTypeFromValue returns a pointer to a valid TextMatchContainsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextMatchContainsTypeFromValue(v string) (*TextMatchContainsType, error) {
	ev := TextMatchContainsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextMatchContainsType: valid values are %v", v, allowedTextMatchContainsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextMatchContainsType) IsValid() bool {
	for _, existing := range allowedTextMatchContainsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextMatchContainsType value.
func (v TextMatchContainsType) Ptr() *TextMatchContainsType {
	return &v
}
