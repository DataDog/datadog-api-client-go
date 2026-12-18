// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CSMThreatsAgentEventsResponseStatus The status of the response.
type CSMThreatsAgentEventsResponseStatus string

// List of CSMThreatsAgentEventsResponseStatus.
const (
	CSMTHREATSAGENTEVENTSRESPONSESTATUS_DONE    CSMThreatsAgentEventsResponseStatus = "done"
	CSMTHREATSAGENTEVENTSRESPONSESTATUS_TIMEOUT CSMThreatsAgentEventsResponseStatus = "timeout"
)

var allowedCSMThreatsAgentEventsResponseStatusEnumValues = []CSMThreatsAgentEventsResponseStatus{
	CSMTHREATSAGENTEVENTSRESPONSESTATUS_DONE,
	CSMTHREATSAGENTEVENTSRESPONSESTATUS_TIMEOUT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CSMThreatsAgentEventsResponseStatus) GetAllowedValues() []CSMThreatsAgentEventsResponseStatus {
	return allowedCSMThreatsAgentEventsResponseStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CSMThreatsAgentEventsResponseStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CSMThreatsAgentEventsResponseStatus(value)
	return nil
}

// NewCSMThreatsAgentEventsResponseStatusFromValue returns a pointer to a valid CSMThreatsAgentEventsResponseStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCSMThreatsAgentEventsResponseStatusFromValue(v string) (*CSMThreatsAgentEventsResponseStatus, error) {
	ev := CSMThreatsAgentEventsResponseStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CSMThreatsAgentEventsResponseStatus: valid values are %v", v, allowedCSMThreatsAgentEventsResponseStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CSMThreatsAgentEventsResponseStatus) IsValid() bool {
	for _, existing := range allowedCSMThreatsAgentEventsResponseStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CSMThreatsAgentEventsResponseStatus value.
func (v CSMThreatsAgentEventsResponseStatus) Ptr() *CSMThreatsAgentEventsResponseStatus {
	return &v
}
