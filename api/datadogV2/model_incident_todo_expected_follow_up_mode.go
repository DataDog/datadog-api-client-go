// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTodoExpectedFollowUpMode The mode required to write a legacy incident todo.
type IncidentTodoExpectedFollowUpMode string

// List of IncidentTodoExpectedFollowUpMode.
const (
	INCIDENTTODOEXPECTEDFOLLOWUPMODE_LEGACY IncidentTodoExpectedFollowUpMode = "legacy"
)

var allowedIncidentTodoExpectedFollowUpModeEnumValues = []IncidentTodoExpectedFollowUpMode{
	INCIDENTTODOEXPECTEDFOLLOWUPMODE_LEGACY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentTodoExpectedFollowUpMode) GetAllowedValues() []IncidentTodoExpectedFollowUpMode {
	return allowedIncidentTodoExpectedFollowUpModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentTodoExpectedFollowUpMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentTodoExpectedFollowUpMode(value)
	return nil
}

// NewIncidentTodoExpectedFollowUpModeFromValue returns a pointer to a valid IncidentTodoExpectedFollowUpMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentTodoExpectedFollowUpModeFromValue(v string) (*IncidentTodoExpectedFollowUpMode, error) {
	ev := IncidentTodoExpectedFollowUpMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentTodoExpectedFollowUpMode: valid values are %v", v, allowedIncidentTodoExpectedFollowUpModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentTodoExpectedFollowUpMode) IsValid() bool {
	for _, existing := range allowedIncidentTodoExpectedFollowUpModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentTodoExpectedFollowUpMode value.
func (v IncidentTodoExpectedFollowUpMode) Ptr() *IncidentTodoExpectedFollowUpMode {
	return &v
}
