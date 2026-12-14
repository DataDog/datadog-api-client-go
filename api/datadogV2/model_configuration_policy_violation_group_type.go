// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyViolationGroupType Indicates that the resource is of type `configuration_policy_violation_groups`.
type ConfigurationPolicyViolationGroupType string

// List of ConfigurationPolicyViolationGroupType.
const (
	CONFIGURATIONPOLICYVIOLATIONGROUPTYPE_CONFIGURATION_POLICY_VIOLATION_GROUPS ConfigurationPolicyViolationGroupType = "configuration_policy_violation_groups"
)

var allowedConfigurationPolicyViolationGroupTypeEnumValues = []ConfigurationPolicyViolationGroupType{
	CONFIGURATIONPOLICYVIOLATIONGROUPTYPE_CONFIGURATION_POLICY_VIOLATION_GROUPS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ConfigurationPolicyViolationGroupType) GetAllowedValues() []ConfigurationPolicyViolationGroupType {
	return allowedConfigurationPolicyViolationGroupTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ConfigurationPolicyViolationGroupType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ConfigurationPolicyViolationGroupType(value)
	return nil
}

// NewConfigurationPolicyViolationGroupTypeFromValue returns a pointer to a valid ConfigurationPolicyViolationGroupType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewConfigurationPolicyViolationGroupTypeFromValue(v string) (*ConfigurationPolicyViolationGroupType, error) {
	ev := ConfigurationPolicyViolationGroupType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ConfigurationPolicyViolationGroupType: valid values are %v", v, allowedConfigurationPolicyViolationGroupTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ConfigurationPolicyViolationGroupType) IsValid() bool {
	for _, existing := range allowedConfigurationPolicyViolationGroupTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ConfigurationPolicyViolationGroupType value.
func (v ConfigurationPolicyViolationGroupType) Ptr() *ConfigurationPolicyViolationGroupType {
	return &v
}
