// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineAggregationKeyProcessorType Type of aggregation key processor.
type EventPipelineAggregationKeyProcessorType string

// List of EventPipelineAggregationKeyProcessorType.
const (
	EVENTPIPELINEAGGREGATIONKEYPROCESSORTYPE_AGGREGATION_KEY_PROCESSOR EventPipelineAggregationKeyProcessorType = "aggregation-key-processor"
)

var allowedEventPipelineAggregationKeyProcessorTypeEnumValues = []EventPipelineAggregationKeyProcessorType{
	EVENTPIPELINEAGGREGATIONKEYPROCESSORTYPE_AGGREGATION_KEY_PROCESSOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineAggregationKeyProcessorType) GetAllowedValues() []EventPipelineAggregationKeyProcessorType {
	return allowedEventPipelineAggregationKeyProcessorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineAggregationKeyProcessorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineAggregationKeyProcessorType(value)
	return nil
}

// NewEventPipelineAggregationKeyProcessorTypeFromValue returns a pointer to a valid EventPipelineAggregationKeyProcessorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineAggregationKeyProcessorTypeFromValue(v string) (*EventPipelineAggregationKeyProcessorType, error) {
	ev := EventPipelineAggregationKeyProcessorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineAggregationKeyProcessorType: valid values are %v", v, allowedEventPipelineAggregationKeyProcessorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineAggregationKeyProcessorType) IsValid() bool {
	for _, existing := range allowedEventPipelineAggregationKeyProcessorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineAggregationKeyProcessorType value.
func (v EventPipelineAggregationKeyProcessorType) Ptr() *EventPipelineAggregationKeyProcessorType {
	return &v
}
