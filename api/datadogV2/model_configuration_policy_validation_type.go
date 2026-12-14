// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyValidationType Indicates that the resource is of type `configuration_policy_validations`.
type ConfigurationPolicyValidationType string

// List of ConfigurationPolicyValidationType.
const (
	CONFIGURATIONPOLICYVALIDATIONTYPE_CONFIGURATION_POLICY_VALIDATIONS ConfigurationPolicyValidationType = "configuration_policy_validations"
)

var allowedConfigurationPolicyValidationTypeEnumValues = []ConfigurationPolicyValidationType{
	CONFIGURATIONPOLICYVALIDATIONTYPE_CONFIGURATION_POLICY_VALIDATIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ConfigurationPolicyValidationType) GetAllowedValues() []ConfigurationPolicyValidationType {
	return allowedConfigurationPolicyValidationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ConfigurationPolicyValidationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ConfigurationPolicyValidationType(value)
	return nil
}

// NewConfigurationPolicyValidationTypeFromValue returns a pointer to a valid ConfigurationPolicyValidationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewConfigurationPolicyValidationTypeFromValue(v string) (*ConfigurationPolicyValidationType, error) {
	ev := ConfigurationPolicyValidationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ConfigurationPolicyValidationType: valid values are %v", v, allowedConfigurationPolicyValidationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ConfigurationPolicyValidationType) IsValid() bool {
	for _, existing := range allowedConfigurationPolicyValidationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ConfigurationPolicyValidationType value.
func (v ConfigurationPolicyValidationType) Ptr() *ConfigurationPolicyValidationType {
	return &v
}
