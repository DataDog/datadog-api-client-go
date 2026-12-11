// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineGrokParserType Type of grok parser.
type EventPipelineGrokParserType string

// List of EventPipelineGrokParserType.
const (
	EVENTPIPELINEGROKPARSERTYPE_GROK_PARSER EventPipelineGrokParserType = "grok-parser"
)

var allowedEventPipelineGrokParserTypeEnumValues = []EventPipelineGrokParserType{
	EVENTPIPELINEGROKPARSERTYPE_GROK_PARSER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineGrokParserType) GetAllowedValues() []EventPipelineGrokParserType {
	return allowedEventPipelineGrokParserTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineGrokParserType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineGrokParserType(value)
	return nil
}

// NewEventPipelineGrokParserTypeFromValue returns a pointer to a valid EventPipelineGrokParserType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineGrokParserTypeFromValue(v string) (*EventPipelineGrokParserType, error) {
	ev := EventPipelineGrokParserType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineGrokParserType: valid values are %v", v, allowedEventPipelineGrokParserTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineGrokParserType) IsValid() bool {
	for _, existing := range allowedEventPipelineGrokParserTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineGrokParserType value.
func (v EventPipelineGrokParserType) Ptr() *EventPipelineGrokParserType {
	return &v
}
