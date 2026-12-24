// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SLOWidgetDefinitionViewType SLOWidget Definition View Type.
type SLOWidgetDefinitionViewType string

// List of SLOWidgetDefinitionViewType.
const (
	SLOWIDGETDEFINITIONVIEWTYPE_DETAIL SLOWidgetDefinitionViewType = "detail"
)

var allowedSLOWidgetDefinitionViewTypeEnumValues = []SLOWidgetDefinitionViewType{
	SLOWIDGETDEFINITIONVIEWTYPE_DETAIL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SLOWidgetDefinitionViewType) GetAllowedValues() []SLOWidgetDefinitionViewType {
	return allowedSLOWidgetDefinitionViewTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SLOWidgetDefinitionViewType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SLOWidgetDefinitionViewType(value)
	return nil
}

// NewSLOWidgetDefinitionViewTypeFromValue returns a pointer to a valid SLOWidgetDefinitionViewType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSLOWidgetDefinitionViewTypeFromValue(v string) (*SLOWidgetDefinitionViewType, error) {
	ev := SLOWidgetDefinitionViewType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SLOWidgetDefinitionViewType: valid values are %v", v, allowedSLOWidgetDefinitionViewTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SLOWidgetDefinitionViewType) IsValid() bool {
	for _, existing := range allowedSLOWidgetDefinitionViewTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SLOWidgetDefinitionViewType value.
func (v SLOWidgetDefinitionViewType) Ptr() *SLOWidgetDefinitionViewType {
	return &v
}
