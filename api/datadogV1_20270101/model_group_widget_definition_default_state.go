// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GroupWidgetDefinitionDefaultState Group Widget Definition Default State.
type GroupWidgetDefinitionDefaultState string

// List of GroupWidgetDefinitionDefaultState.
const (
	GROUPWIDGETDEFINITIONDEFAULTSTATE_OPEN   GroupWidgetDefinitionDefaultState = "open"
	GROUPWIDGETDEFINITIONDEFAULTSTATE_CLOSED GroupWidgetDefinitionDefaultState = "closed"
)

var allowedGroupWidgetDefinitionDefaultStateEnumValues = []GroupWidgetDefinitionDefaultState{
	GROUPWIDGETDEFINITIONDEFAULTSTATE_OPEN,
	GROUPWIDGETDEFINITIONDEFAULTSTATE_CLOSED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GroupWidgetDefinitionDefaultState) GetAllowedValues() []GroupWidgetDefinitionDefaultState {
	return allowedGroupWidgetDefinitionDefaultStateEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GroupWidgetDefinitionDefaultState) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GroupWidgetDefinitionDefaultState(value)
	return nil
}

// NewGroupWidgetDefinitionDefaultStateFromValue returns a pointer to a valid GroupWidgetDefinitionDefaultState
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGroupWidgetDefinitionDefaultStateFromValue(v string) (*GroupWidgetDefinitionDefaultState, error) {
	ev := GroupWidgetDefinitionDefaultState(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GroupWidgetDefinitionDefaultState: valid values are %v", v, allowedGroupWidgetDefinitionDefaultStateEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GroupWidgetDefinitionDefaultState) IsValid() bool {
	for _, existing := range allowedGroupWidgetDefinitionDefaultStateEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GroupWidgetDefinitionDefaultState value.
func (v GroupWidgetDefinitionDefaultState) Ptr() *GroupWidgetDefinitionDefaultState {
	return &v
}
