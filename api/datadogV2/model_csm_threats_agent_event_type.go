// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CSMThreatsAgentEventType Type of the event.
type CSMThreatsAgentEventType string

// List of CSMThreatsAgentEventType.
const (
	CSMTHREATSAGENTEVENTTYPE_SECRUNTIME CSMThreatsAgentEventType = "secruntime"
)

var allowedCSMThreatsAgentEventTypeEnumValues = []CSMThreatsAgentEventType{
	CSMTHREATSAGENTEVENTTYPE_SECRUNTIME,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CSMThreatsAgentEventType) GetAllowedValues() []CSMThreatsAgentEventType {
	return allowedCSMThreatsAgentEventTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CSMThreatsAgentEventType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CSMThreatsAgentEventType(value)
	return nil
}

// NewCSMThreatsAgentEventTypeFromValue returns a pointer to a valid CSMThreatsAgentEventType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCSMThreatsAgentEventTypeFromValue(v string) (*CSMThreatsAgentEventType, error) {
	ev := CSMThreatsAgentEventType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CSMThreatsAgentEventType: valid values are %v", v, allowedCSMThreatsAgentEventTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CSMThreatsAgentEventType) IsValid() bool {
	for _, existing := range allowedCSMThreatsAgentEventTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CSMThreatsAgentEventType value.
func (v CSMThreatsAgentEventType) Ptr() *CSMThreatsAgentEventType {
	return &v
}
