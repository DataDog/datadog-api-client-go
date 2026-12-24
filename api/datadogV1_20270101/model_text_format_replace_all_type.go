// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextFormatReplaceAllType Type discriminator.
type TextFormatReplaceAllType string

// List of TextFormatReplaceAllType.
const (
	TEXTFORMATREPLACEALLTYPE_ALL TextFormatReplaceAllType = "all"
)

var allowedTextFormatReplaceAllTypeEnumValues = []TextFormatReplaceAllType{
	TEXTFORMATREPLACEALLTYPE_ALL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextFormatReplaceAllType) GetAllowedValues() []TextFormatReplaceAllType {
	return allowedTextFormatReplaceAllTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextFormatReplaceAllType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextFormatReplaceAllType(value)
	return nil
}

// NewTextFormatReplaceAllTypeFromValue returns a pointer to a valid TextFormatReplaceAllType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextFormatReplaceAllTypeFromValue(v string) (*TextFormatReplaceAllType, error) {
	ev := TextFormatReplaceAllType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextFormatReplaceAllType: valid values are %v", v, allowedTextFormatReplaceAllTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextFormatReplaceAllType) IsValid() bool {
	for _, existing := range allowedTextFormatReplaceAllTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextFormatReplaceAllType value.
func (v TextFormatReplaceAllType) Ptr() *TextFormatReplaceAllType {
	return &v
}
