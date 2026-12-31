// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatchEndsWithType Type discriminator.
type TextMatchEndsWithType string

// List of TextMatchEndsWithType.
const (
	TEXTMATCHENDSWITHTYPE_ENDS_WITH TextMatchEndsWithType = "ends_with"
)

var allowedTextMatchEndsWithTypeEnumValues = []TextMatchEndsWithType{
	TEXTMATCHENDSWITHTYPE_ENDS_WITH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextMatchEndsWithType) GetAllowedValues() []TextMatchEndsWithType {
	return allowedTextMatchEndsWithTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextMatchEndsWithType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextMatchEndsWithType(value)
	return nil
}

// NewTextMatchEndsWithTypeFromValue returns a pointer to a valid TextMatchEndsWithType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextMatchEndsWithTypeFromValue(v string) (*TextMatchEndsWithType, error) {
	ev := TextMatchEndsWithType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextMatchEndsWithType: valid values are %v", v, allowedTextMatchEndsWithTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextMatchEndsWithType) IsValid() bool {
	for _, existing := range allowedTextMatchEndsWithTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextMatchEndsWithType value.
func (v TextMatchEndsWithType) Ptr() *TextMatchEndsWithType {
	return &v
}
