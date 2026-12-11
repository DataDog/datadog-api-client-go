// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineStringBuilderProcessorType Type of string builder processor.
type EventPipelineStringBuilderProcessorType string

// List of EventPipelineStringBuilderProcessorType.
const (
	EVENTPIPELINESTRINGBUILDERPROCESSORTYPE_STRING_BUILDER_PROCESSOR EventPipelineStringBuilderProcessorType = "string-builder-processor"
)

var allowedEventPipelineStringBuilderProcessorTypeEnumValues = []EventPipelineStringBuilderProcessorType{
	EVENTPIPELINESTRINGBUILDERPROCESSORTYPE_STRING_BUILDER_PROCESSOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineStringBuilderProcessorType) GetAllowedValues() []EventPipelineStringBuilderProcessorType {
	return allowedEventPipelineStringBuilderProcessorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineStringBuilderProcessorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineStringBuilderProcessorType(value)
	return nil
}

// NewEventPipelineStringBuilderProcessorTypeFromValue returns a pointer to a valid EventPipelineStringBuilderProcessorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineStringBuilderProcessorTypeFromValue(v string) (*EventPipelineStringBuilderProcessorType, error) {
	ev := EventPipelineStringBuilderProcessorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineStringBuilderProcessorType: valid values are %v", v, allowedEventPipelineStringBuilderProcessorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineStringBuilderProcessorType) IsValid() bool {
	for _, existing := range allowedEventPipelineStringBuilderProcessorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineStringBuilderProcessorType value.
func (v EventPipelineStringBuilderProcessorType) Ptr() *EventPipelineStringBuilderProcessorType {
	return &v
}
