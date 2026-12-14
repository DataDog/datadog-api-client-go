// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserConfigurationPolicyType Indicates that the resource is of type `user_configuration_policies`.
type UserConfigurationPolicyType string

// List of UserConfigurationPolicyType.
const (
	USERCONFIGURATIONPOLICYTYPE_USER_CONFIGURATION_POLICIES UserConfigurationPolicyType = "user_configuration_policies"
)

var allowedUserConfigurationPolicyTypeEnumValues = []UserConfigurationPolicyType{
	USERCONFIGURATIONPOLICYTYPE_USER_CONFIGURATION_POLICIES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *UserConfigurationPolicyType) GetAllowedValues() []UserConfigurationPolicyType {
	return allowedUserConfigurationPolicyTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *UserConfigurationPolicyType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = UserConfigurationPolicyType(value)
	return nil
}

// NewUserConfigurationPolicyTypeFromValue returns a pointer to a valid UserConfigurationPolicyType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewUserConfigurationPolicyTypeFromValue(v string) (*UserConfigurationPolicyType, error) {
	ev := UserConfigurationPolicyType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for UserConfigurationPolicyType: valid values are %v", v, allowedUserConfigurationPolicyTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v UserConfigurationPolicyType) IsValid() bool {
	for _, existing := range allowedUserConfigurationPolicyTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to UserConfigurationPolicyType value.
func (v UserConfigurationPolicyType) Ptr() *UserConfigurationPolicyType {
	return &v
}
