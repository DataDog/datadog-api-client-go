// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineAttributeRemapperType Type of attribute remapper.
type EventPipelineAttributeRemapperType string

// List of EventPipelineAttributeRemapperType.
const (
	EVENTPIPELINEATTRIBUTEREMAPPERTYPE_ATTRIBUTE_REMAPPER EventPipelineAttributeRemapperType = "attribute-remapper"
)

var allowedEventPipelineAttributeRemapperTypeEnumValues = []EventPipelineAttributeRemapperType{
	EVENTPIPELINEATTRIBUTEREMAPPERTYPE_ATTRIBUTE_REMAPPER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineAttributeRemapperType) GetAllowedValues() []EventPipelineAttributeRemapperType {
	return allowedEventPipelineAttributeRemapperTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineAttributeRemapperType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineAttributeRemapperType(value)
	return nil
}

// NewEventPipelineAttributeRemapperTypeFromValue returns a pointer to a valid EventPipelineAttributeRemapperType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineAttributeRemapperTypeFromValue(v string) (*EventPipelineAttributeRemapperType, error) {
	ev := EventPipelineAttributeRemapperType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineAttributeRemapperType: valid values are %v", v, allowedEventPipelineAttributeRemapperTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineAttributeRemapperType) IsValid() bool {
	for _, existing := range allowedEventPipelineAttributeRemapperTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineAttributeRemapperType value.
func (v EventPipelineAttributeRemapperType) Ptr() *EventPipelineAttributeRemapperType {
	return &v
}
