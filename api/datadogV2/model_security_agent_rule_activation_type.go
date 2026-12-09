// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentRuleActivationType Resource type for a Bits Security Analyst detection rule activation.
type SecurityAgentRuleActivationType string

// List of SecurityAgentRuleActivationType.
const (
	SECURITYAGENTRULEACTIVATIONTYPE_RULE_ACTIVATION SecurityAgentRuleActivationType = "rule_activation"
)

var allowedSecurityAgentRuleActivationTypeEnumValues = []SecurityAgentRuleActivationType{
	SECURITYAGENTRULEACTIVATIONTYPE_RULE_ACTIVATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentRuleActivationType) GetAllowedValues() []SecurityAgentRuleActivationType {
	return allowedSecurityAgentRuleActivationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentRuleActivationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentRuleActivationType(value)
	return nil
}

// NewSecurityAgentRuleActivationTypeFromValue returns a pointer to a valid SecurityAgentRuleActivationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentRuleActivationTypeFromValue(v string) (*SecurityAgentRuleActivationType, error) {
	ev := SecurityAgentRuleActivationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentRuleActivationType: valid values are %v", v, allowedSecurityAgentRuleActivationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentRuleActivationType) IsValid() bool {
	for _, existing := range allowedSecurityAgentRuleActivationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentRuleActivationType value.
func (v SecurityAgentRuleActivationType) Ptr() *SecurityAgentRuleActivationType {
	return &v
}
