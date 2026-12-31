// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatchIsNotType Type discriminator.
type TextMatchIsNotType string

// List of TextMatchIsNotType.
const (
	TEXTMATCHISNOTTYPE_IS_NOT TextMatchIsNotType = "is_not"
)

var allowedTextMatchIsNotTypeEnumValues = []TextMatchIsNotType{
	TEXTMATCHISNOTTYPE_IS_NOT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextMatchIsNotType) GetAllowedValues() []TextMatchIsNotType {
	return allowedTextMatchIsNotTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextMatchIsNotType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextMatchIsNotType(value)
	return nil
}

// NewTextMatchIsNotTypeFromValue returns a pointer to a valid TextMatchIsNotType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextMatchIsNotTypeFromValue(v string) (*TextMatchIsNotType, error) {
	ev := TextMatchIsNotType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextMatchIsNotType: valid values are %v", v, allowedTextMatchIsNotTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextMatchIsNotType) IsValid() bool {
	for _, existing := range allowedTextMatchIsNotTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextMatchIsNotType value.
func (v TextMatchIsNotType) Ptr() *TextMatchIsNotType {
	return &v
}
