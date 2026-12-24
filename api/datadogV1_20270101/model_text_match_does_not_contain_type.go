// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatchDoesNotContainType Type discriminator.
type TextMatchDoesNotContainType string

// List of TextMatchDoesNotContainType.
const (
	TEXTMATCHDOESNOTCONTAINTYPE_DOES_NOT_CONTAIN TextMatchDoesNotContainType = "does_not_contain"
)

var allowedTextMatchDoesNotContainTypeEnumValues = []TextMatchDoesNotContainType{
	TEXTMATCHDOESNOTCONTAINTYPE_DOES_NOT_CONTAIN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextMatchDoesNotContainType) GetAllowedValues() []TextMatchDoesNotContainType {
	return allowedTextMatchDoesNotContainTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextMatchDoesNotContainType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextMatchDoesNotContainType(value)
	return nil
}

// NewTextMatchDoesNotContainTypeFromValue returns a pointer to a valid TextMatchDoesNotContainType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextMatchDoesNotContainTypeFromValue(v string) (*TextMatchDoesNotContainType, error) {
	ev := TextMatchDoesNotContainType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextMatchDoesNotContainType: valid values are %v", v, allowedTextMatchDoesNotContainTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextMatchDoesNotContainType) IsValid() bool {
	for _, existing := range allowedTextMatchDoesNotContainTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextMatchDoesNotContainType value.
func (v TextMatchDoesNotContainType) Ptr() *TextMatchDoesNotContainType {
	return &v
}
