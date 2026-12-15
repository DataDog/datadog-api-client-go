// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineVrlProcessorType Type of VRL processor.
type EventPipelineVrlProcessorType string

// List of EventPipelineVrlProcessorType.
const (
	EVENTPIPELINEVRLPROCESSORTYPE_VRL_PROCESSOR EventPipelineVrlProcessorType = "vrl-processor"
)

var allowedEventPipelineVrlProcessorTypeEnumValues = []EventPipelineVrlProcessorType{
	EVENTPIPELINEVRLPROCESSORTYPE_VRL_PROCESSOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineVrlProcessorType) GetAllowedValues() []EventPipelineVrlProcessorType {
	return allowedEventPipelineVrlProcessorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineVrlProcessorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineVrlProcessorType(value)
	return nil
}

// NewEventPipelineVrlProcessorTypeFromValue returns a pointer to a valid EventPipelineVrlProcessorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineVrlProcessorTypeFromValue(v string) (*EventPipelineVrlProcessorType, error) {
	ev := EventPipelineVrlProcessorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineVrlProcessorType: valid values are %v", v, allowedEventPipelineVrlProcessorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineVrlProcessorType) IsValid() bool {
	for _, existing := range allowedEventPipelineVrlProcessorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineVrlProcessorType value.
func (v EventPipelineVrlProcessorType) Ptr() *EventPipelineVrlProcessorType {
	return &v
}
