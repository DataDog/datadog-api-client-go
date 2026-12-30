// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentDetectionRuleType The type of the resource. Always `security_agent_detection_rule`.
type SecurityAgentDetectionRuleType string

// List of SecurityAgentDetectionRuleType.
const (
	SECURITYAGENTDETECTIONRULETYPE_SECURITY_AGENT_DETECTION_RULE SecurityAgentDetectionRuleType = "security_agent_detection_rule"
)

var allowedSecurityAgentDetectionRuleTypeEnumValues = []SecurityAgentDetectionRuleType{
	SECURITYAGENTDETECTIONRULETYPE_SECURITY_AGENT_DETECTION_RULE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentDetectionRuleType) GetAllowedValues() []SecurityAgentDetectionRuleType {
	return allowedSecurityAgentDetectionRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentDetectionRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentDetectionRuleType(value)
	return nil
}

// NewSecurityAgentDetectionRuleTypeFromValue returns a pointer to a valid SecurityAgentDetectionRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentDetectionRuleTypeFromValue(v string) (*SecurityAgentDetectionRuleType, error) {
	ev := SecurityAgentDetectionRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentDetectionRuleType: valid values are %v", v, allowedSecurityAgentDetectionRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentDetectionRuleType) IsValid() bool {
	for _, existing := range allowedSecurityAgentDetectionRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentDetectionRuleType value.
func (v SecurityAgentDetectionRuleType) Ptr() *SecurityAgentDetectionRuleType {
	return &v
}
