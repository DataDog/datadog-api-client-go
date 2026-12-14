// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyValidationChannelType The channel type of the notification rule being validated.
type ConfigurationPolicyValidationChannelType string

// List of ConfigurationPolicyValidationChannelType.
const (
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_SMS   ConfigurationPolicyValidationChannelType = "sms"
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_EMAIL ConfigurationPolicyValidationChannelType = "email"
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_PUSH  ConfigurationPolicyValidationChannelType = "push"
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_VOICE ConfigurationPolicyValidationChannelType = "voice"
)

var allowedConfigurationPolicyValidationChannelTypeEnumValues = []ConfigurationPolicyValidationChannelType{
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_SMS,
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_EMAIL,
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_PUSH,
	CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_VOICE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ConfigurationPolicyValidationChannelType) GetAllowedValues() []ConfigurationPolicyValidationChannelType {
	return allowedConfigurationPolicyValidationChannelTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ConfigurationPolicyValidationChannelType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ConfigurationPolicyValidationChannelType(value)
	return nil
}

// NewConfigurationPolicyValidationChannelTypeFromValue returns a pointer to a valid ConfigurationPolicyValidationChannelType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewConfigurationPolicyValidationChannelTypeFromValue(v string) (*ConfigurationPolicyValidationChannelType, error) {
	ev := ConfigurationPolicyValidationChannelType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ConfigurationPolicyValidationChannelType: valid values are %v", v, allowedConfigurationPolicyValidationChannelTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ConfigurationPolicyValidationChannelType) IsValid() bool {
	for _, existing := range allowedConfigurationPolicyValidationChannelTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ConfigurationPolicyValidationChannelType value.
func (v ConfigurationPolicyValidationChannelType) Ptr() *ConfigurationPolicyValidationChannelType {
	return &v
}
