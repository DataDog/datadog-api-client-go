// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextFormatReplaceSubstringType Type discriminator.
type TextFormatReplaceSubstringType string

// List of TextFormatReplaceSubstringType.
const (
	TEXTFORMATREPLACESUBSTRINGTYPE_SUBSTRING TextFormatReplaceSubstringType = "substring"
)

var allowedTextFormatReplaceSubstringTypeEnumValues = []TextFormatReplaceSubstringType{
	TEXTFORMATREPLACESUBSTRINGTYPE_SUBSTRING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextFormatReplaceSubstringType) GetAllowedValues() []TextFormatReplaceSubstringType {
	return allowedTextFormatReplaceSubstringTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextFormatReplaceSubstringType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextFormatReplaceSubstringType(value)
	return nil
}

// NewTextFormatReplaceSubstringTypeFromValue returns a pointer to a valid TextFormatReplaceSubstringType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextFormatReplaceSubstringTypeFromValue(v string) (*TextFormatReplaceSubstringType, error) {
	ev := TextFormatReplaceSubstringType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextFormatReplaceSubstringType: valid values are %v", v, allowedTextFormatReplaceSubstringTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextFormatReplaceSubstringType) IsValid() bool {
	for _, existing := range allowedTextFormatReplaceSubstringTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextFormatReplaceSubstringType value.
func (v TextFormatReplaceSubstringType) Ptr() *TextFormatReplaceSubstringType {
	return &v
}
