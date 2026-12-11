// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineOrderType The type of the resource. The value should always be `event_pipeline_order`.
type EventPipelineOrderType string

// List of EventPipelineOrderType.
const (
	EVENTPIPELINEORDERTYPE_EVENT_PIPELINE_ORDER EventPipelineOrderType = "event_pipeline_order"
)

var allowedEventPipelineOrderTypeEnumValues = []EventPipelineOrderType{
	EVENTPIPELINEORDERTYPE_EVENT_PIPELINE_ORDER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineOrderType) GetAllowedValues() []EventPipelineOrderType {
	return allowedEventPipelineOrderTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineOrderType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineOrderType(value)
	return nil
}

// NewEventPipelineOrderTypeFromValue returns a pointer to a valid EventPipelineOrderType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineOrderTypeFromValue(v string) (*EventPipelineOrderType, error) {
	ev := EventPipelineOrderType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineOrderType: valid values are %v", v, allowedEventPipelineOrderTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineOrderType) IsValid() bool {
	for _, existing := range allowedEventPipelineOrderTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineOrderType value.
func (v EventPipelineOrderType) Ptr() *EventPipelineOrderType {
	return &v
}
