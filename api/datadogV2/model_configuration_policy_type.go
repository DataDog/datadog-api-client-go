// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyType Indicates that the resource is of type `configuration_policies`.
type ConfigurationPolicyType string

// List of ConfigurationPolicyType.
const (
	CONFIGURATIONPOLICYTYPE_CONFIGURATION_POLICIES ConfigurationPolicyType = "configuration_policies"
)

var allowedConfigurationPolicyTypeEnumValues = []ConfigurationPolicyType{
	CONFIGURATIONPOLICYTYPE_CONFIGURATION_POLICIES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ConfigurationPolicyType) GetAllowedValues() []ConfigurationPolicyType {
	return allowedConfigurationPolicyTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ConfigurationPolicyType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ConfigurationPolicyType(value)
	return nil
}

// NewConfigurationPolicyTypeFromValue returns a pointer to a valid ConfigurationPolicyType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewConfigurationPolicyTypeFromValue(v string) (*ConfigurationPolicyType, error) {
	ev := ConfigurationPolicyType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ConfigurationPolicyType: valid values are %v", v, allowedConfigurationPolicyTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ConfigurationPolicyType) IsValid() bool {
	for _, existing := range allowedConfigurationPolicyTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ConfigurationPolicyType value.
func (v ConfigurationPolicyType) Ptr() *ConfigurationPolicyType {
	return &v
}
