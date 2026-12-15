// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineCategoryProcessorType Type of category processor.
type EventPipelineCategoryProcessorType string

// List of EventPipelineCategoryProcessorType.
const (
	EVENTPIPELINECATEGORYPROCESSORTYPE_CATEGORY_PROCESSOR EventPipelineCategoryProcessorType = "category-processor"
)

var allowedEventPipelineCategoryProcessorTypeEnumValues = []EventPipelineCategoryProcessorType{
	EVENTPIPELINECATEGORYPROCESSORTYPE_CATEGORY_PROCESSOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineCategoryProcessorType) GetAllowedValues() []EventPipelineCategoryProcessorType {
	return allowedEventPipelineCategoryProcessorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineCategoryProcessorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineCategoryProcessorType(value)
	return nil
}

// NewEventPipelineCategoryProcessorTypeFromValue returns a pointer to a valid EventPipelineCategoryProcessorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineCategoryProcessorTypeFromValue(v string) (*EventPipelineCategoryProcessorType, error) {
	ev := EventPipelineCategoryProcessorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineCategoryProcessorType: valid values are %v", v, allowedEventPipelineCategoryProcessorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineCategoryProcessorType) IsValid() bool {
	for _, existing := range allowedEventPipelineCategoryProcessorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineCategoryProcessorType value.
func (v EventPipelineCategoryProcessorType) Ptr() *EventPipelineCategoryProcessorType {
	return &v
}
