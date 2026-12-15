// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineStatusRemapperType Type of status remapper.
type EventPipelineStatusRemapperType string

// List of EventPipelineStatusRemapperType.
const (
	EVENTPIPELINESTATUSREMAPPERTYPE_STATUS_REMAPPER EventPipelineStatusRemapperType = "status-remapper"
)

var allowedEventPipelineStatusRemapperTypeEnumValues = []EventPipelineStatusRemapperType{
	EVENTPIPELINESTATUSREMAPPERTYPE_STATUS_REMAPPER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineStatusRemapperType) GetAllowedValues() []EventPipelineStatusRemapperType {
	return allowedEventPipelineStatusRemapperTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineStatusRemapperType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineStatusRemapperType(value)
	return nil
}

// NewEventPipelineStatusRemapperTypeFromValue returns a pointer to a valid EventPipelineStatusRemapperType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineStatusRemapperTypeFromValue(v string) (*EventPipelineStatusRemapperType, error) {
	ev := EventPipelineStatusRemapperType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineStatusRemapperType: valid values are %v", v, allowedEventPipelineStatusRemapperTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineStatusRemapperType) IsValid() bool {
	for _, existing := range allowedEventPipelineStatusRemapperTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineStatusRemapperType value.
func (v EventPipelineStatusRemapperType) Ptr() *EventPipelineStatusRemapperType {
	return &v
}
