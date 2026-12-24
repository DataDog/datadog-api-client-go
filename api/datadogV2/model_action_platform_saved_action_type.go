// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformSavedActionType Resource type.
type ActionPlatformSavedActionType string

// List of ActionPlatformSavedActionType.
const (
	ACTIONPLATFORMSAVEDACTIONTYPE_SAVED_ACTIONS ActionPlatformSavedActionType = "saved_actions"
)

var allowedActionPlatformSavedActionTypeEnumValues = []ActionPlatformSavedActionType{
	ACTIONPLATFORMSAVEDACTIONTYPE_SAVED_ACTIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ActionPlatformSavedActionType) GetAllowedValues() []ActionPlatformSavedActionType {
	return allowedActionPlatformSavedActionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ActionPlatformSavedActionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ActionPlatformSavedActionType(value)
	return nil
}

// NewActionPlatformSavedActionTypeFromValue returns a pointer to a valid ActionPlatformSavedActionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewActionPlatformSavedActionTypeFromValue(v string) (*ActionPlatformSavedActionType, error) {
	ev := ActionPlatformSavedActionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ActionPlatformSavedActionType: valid values are %v", v, allowedActionPlatformSavedActionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ActionPlatformSavedActionType) IsValid() bool {
	for _, existing := range allowedActionPlatformSavedActionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ActionPlatformSavedActionType value.
func (v ActionPlatformSavedActionType) Ptr() *ActionPlatformSavedActionType {
	return &v
}
