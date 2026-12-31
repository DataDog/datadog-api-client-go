// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatchStartsWithType Type discriminator.
type TextMatchStartsWithType string

// List of TextMatchStartsWithType.
const (
	TEXTMATCHSTARTSWITHTYPE_STARTS_WITH TextMatchStartsWithType = "starts_with"
)

var allowedTextMatchStartsWithTypeEnumValues = []TextMatchStartsWithType{
	TEXTMATCHSTARTSWITHTYPE_STARTS_WITH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TextMatchStartsWithType) GetAllowedValues() []TextMatchStartsWithType {
	return allowedTextMatchStartsWithTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TextMatchStartsWithType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TextMatchStartsWithType(value)
	return nil
}

// NewTextMatchStartsWithTypeFromValue returns a pointer to a valid TextMatchStartsWithType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTextMatchStartsWithTypeFromValue(v string) (*TextMatchStartsWithType, error) {
	ev := TextMatchStartsWithType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TextMatchStartsWithType: valid values are %v", v, allowedTextMatchStartsWithTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TextMatchStartsWithType) IsValid() bool {
	for _, existing := range allowedTextMatchStartsWithTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TextMatchStartsWithType value.
func (v TextMatchStartsWithType) Ptr() *TextMatchStartsWithType {
	return &v
}
