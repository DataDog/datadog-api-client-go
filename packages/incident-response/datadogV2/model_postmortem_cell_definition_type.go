// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// PostmortemCellDefinitionType The type of the postmortem cell's content.
type PostmortemCellDefinitionType string

// List of PostmortemCellDefinitionType.
const (
	POSTMORTEMCELLDEFINITIONTYPE_MARKDOWN PostmortemCellDefinitionType = "markdown"
)

var allowedPostmortemCellDefinitionTypeEnumValues = []PostmortemCellDefinitionType{
	POSTMORTEMCELLDEFINITIONTYPE_MARKDOWN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *PostmortemCellDefinitionType) GetAllowedValues() []PostmortemCellDefinitionType {
	return allowedPostmortemCellDefinitionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *PostmortemCellDefinitionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = PostmortemCellDefinitionType(value)
	return nil
}

// NewPostmortemCellDefinitionTypeFromValue returns a pointer to a valid PostmortemCellDefinitionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewPostmortemCellDefinitionTypeFromValue(v string) (*PostmortemCellDefinitionType, error) {
	ev := PostmortemCellDefinitionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for PostmortemCellDefinitionType: valid values are %v", v, allowedPostmortemCellDefinitionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v PostmortemCellDefinitionType) IsValid() bool {
	for _, existing := range allowedPostmortemCellDefinitionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PostmortemCellDefinitionType value.
func (v PostmortemCellDefinitionType) Ptr() *PostmortemCellDefinitionType {
	return &v
}
