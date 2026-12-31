// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatchIsType Type discriminator.
type TextMatchIsType string

// List of TextMatchIsType.
const (
	TEXTMATCHISTYPE_IS TextMatchIsType = "is"
)

var allowedTextMatchIsTypeEnumValues = []TextMatchIsType{
	TEXTMATCHISTYPE_IS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextMatchIsType) GetAllowedValues() []TextMatchIsType {
	return allowedTextMatchIsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextMatchIsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextMatchIsType(value)
	return nil
}

// NewTextMatchIsTypeFromValue returns a pointer to a valid TextMatchIsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextMatchIsTypeFromValue(v string) (*TextMatchIsType, error) {
	ev := TextMatchIsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextMatchIsType: valid values are %v", v, allowedTextMatchIsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextMatchIsType) IsValid() bool {
	for _, existing := range allowedTextMatchIsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextMatchIsType value.
func (v TextMatchIsType) Ptr() *TextMatchIsType {
	return &v
}
