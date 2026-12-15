// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineType The type of the resource. The value should always be `event_pipeline`.
type EventPipelineType string

// List of EventPipelineType.
const (
	EVENTPIPELINETYPE_EVENT_PIPELINE EventPipelineType = "event_pipeline"
)

var allowedEventPipelineTypeEnumValues = []EventPipelineType{
	EVENTPIPELINETYPE_EVENT_PIPELINE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineType) GetAllowedValues() []EventPipelineType {
	return allowedEventPipelineTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineType(value)
	return nil
}

// NewEventPipelineTypeFromValue returns a pointer to a valid EventPipelineType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineTypeFromValue(v string) (*EventPipelineType, error) {
	ev := EventPipelineType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineType: valid values are %v", v, allowedEventPipelineTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineType) IsValid() bool {
	for _, existing := range allowedEventPipelineTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineType value.
func (v EventPipelineType) Ptr() *EventPipelineType {
	return &v
}
