// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSettingsType Resource type for Bits Security Analyst settings.
type SecurityAgentSettingsType string

// List of SecurityAgentSettingsType.
const (
	SECURITYAGENTSETTINGSTYPE_SECURITY_AGENT_SETTINGS SecurityAgentSettingsType = "security_agent_settings"
)

var allowedSecurityAgentSettingsTypeEnumValues = []SecurityAgentSettingsType{
	SECURITYAGENTSETTINGSTYPE_SECURITY_AGENT_SETTINGS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSettingsType) GetAllowedValues() []SecurityAgentSettingsType {
	return allowedSecurityAgentSettingsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSettingsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSettingsType(value)
	return nil
}

// NewSecurityAgentSettingsTypeFromValue returns a pointer to a valid SecurityAgentSettingsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSettingsTypeFromValue(v string) (*SecurityAgentSettingsType, error) {
	ev := SecurityAgentSettingsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSettingsType: valid values are %v", v, allowedSecurityAgentSettingsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSettingsType) IsValid() bool {
	for _, existing := range allowedSecurityAgentSettingsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSettingsType value.
func (v SecurityAgentSettingsType) Ptr() *SecurityAgentSettingsType {
	return &v
}
