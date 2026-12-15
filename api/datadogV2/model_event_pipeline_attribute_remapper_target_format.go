// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineAttributeRemapperTargetFormat If the `target_type` of the remapper is `attribute`, try to cast the value to a new specific type.
// If the cast is not possible, the original type is kept. `string`, `integer`, or `double` are the possible types.
// If the `target_type` is `tag`, this parameter may not be specified.
type EventPipelineAttributeRemapperTargetFormat string

// List of EventPipelineAttributeRemapperTargetFormat.
const (
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_AUTO    EventPipelineAttributeRemapperTargetFormat = "auto"
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_STRING  EventPipelineAttributeRemapperTargetFormat = "string"
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_INTEGER EventPipelineAttributeRemapperTargetFormat = "integer"
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_DOUBLE  EventPipelineAttributeRemapperTargetFormat = "double"
)

var allowedEventPipelineAttributeRemapperTargetFormatEnumValues = []EventPipelineAttributeRemapperTargetFormat{
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_AUTO,
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_STRING,
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_INTEGER,
	EVENTPIPELINEATTRIBUTEREMAPPERTARGETFORMAT_DOUBLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventPipelineAttributeRemapperTargetFormat) GetAllowedValues() []EventPipelineAttributeRemapperTargetFormat {
	return allowedEventPipelineAttributeRemapperTargetFormatEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventPipelineAttributeRemapperTargetFormat) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventPipelineAttributeRemapperTargetFormat(value)
	return nil
}

// NewEventPipelineAttributeRemapperTargetFormatFromValue returns a pointer to a valid EventPipelineAttributeRemapperTargetFormat
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventPipelineAttributeRemapperTargetFormatFromValue(v string) (*EventPipelineAttributeRemapperTargetFormat, error) {
	ev := EventPipelineAttributeRemapperTargetFormat(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventPipelineAttributeRemapperTargetFormat: valid values are %v", v, allowedEventPipelineAttributeRemapperTargetFormatEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventPipelineAttributeRemapperTargetFormat) IsValid() bool {
	for _, existing := range allowedEventPipelineAttributeRemapperTargetFormatEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventPipelineAttributeRemapperTargetFormat value.
func (v EventPipelineAttributeRemapperTargetFormat) Ptr() *EventPipelineAttributeRemapperTargetFormat {
	return &v
}
