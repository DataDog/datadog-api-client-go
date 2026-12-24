// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformSavedActionAttributesVisibility Saved action visibility.
type ActionPlatformSavedActionAttributesVisibility string

// List of ActionPlatformSavedActionAttributesVisibility.
const (
	ACTIONPLATFORMSAVEDACTIONATTRIBUTESVISIBILITY_USER ActionPlatformSavedActionAttributesVisibility = "USER"
	ACTIONPLATFORMSAVEDACTIONATTRIBUTESVISIBILITY_ORG  ActionPlatformSavedActionAttributesVisibility = "ORG"
)

var allowedActionPlatformSavedActionAttributesVisibilityEnumValues = []ActionPlatformSavedActionAttributesVisibility{
	ACTIONPLATFORMSAVEDACTIONATTRIBUTESVISIBILITY_USER,
	ACTIONPLATFORMSAVEDACTIONATTRIBUTESVISIBILITY_ORG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ActionPlatformSavedActionAttributesVisibility) GetAllowedValues() []ActionPlatformSavedActionAttributesVisibility {
	return allowedActionPlatformSavedActionAttributesVisibilityEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ActionPlatformSavedActionAttributesVisibility) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ActionPlatformSavedActionAttributesVisibility(value)
	return nil
}

// NewActionPlatformSavedActionAttributesVisibilityFromValue returns a pointer to a valid ActionPlatformSavedActionAttributesVisibility
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewActionPlatformSavedActionAttributesVisibilityFromValue(v string) (*ActionPlatformSavedActionAttributesVisibility, error) {
	ev := ActionPlatformSavedActionAttributesVisibility(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ActionPlatformSavedActionAttributesVisibility: valid values are %v", v, allowedActionPlatformSavedActionAttributesVisibilityEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ActionPlatformSavedActionAttributesVisibility) IsValid() bool {
	for _, existing := range allowedActionPlatformSavedActionAttributesVisibilityEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ActionPlatformSavedActionAttributesVisibility value.
func (v ActionPlatformSavedActionAttributesVisibility) Ptr() *ActionPlatformSavedActionAttributesVisibility {
	return &v
}
