// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineLookupProcessorType Type of lookup processor.
type EventPipelineLookupProcessorType string

// List of EventPipelineLookupProcessorType.
const (
	EVENTPIPELINELOOKUPPROCESSORTYPE_LOOKUP_PROCESSOR EventPipelineLookupProcessorType = "lookup-processor"
)

var allowedEventPipelineLookupProcessorTypeEnumValues = []EventPipelineLookupProcessorType{
	EVENTPIPELINELOOKUPPROCESSORTYPE_LOOKUP_PROCESSOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineLookupProcessorType) GetAllowedValues() []EventPipelineLookupProcessorType {
	return allowedEventPipelineLookupProcessorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineLookupProcessorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineLookupProcessorType(value)
	return nil
}

// NewEventPipelineLookupProcessorTypeFromValue returns a pointer to a valid EventPipelineLookupProcessorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineLookupProcessorTypeFromValue(v string) (*EventPipelineLookupProcessorType, error) {
	ev := EventPipelineLookupProcessorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineLookupProcessorType: valid values are %v", v, allowedEventPipelineLookupProcessorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineLookupProcessorType) IsValid() bool {
	for _, existing := range allowedEventPipelineLookupProcessorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineLookupProcessorType value.
func (v EventPipelineLookupProcessorType) Ptr() *EventPipelineLookupProcessorType {
	return &v
}
