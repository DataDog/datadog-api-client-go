// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSkillType Type of the skill resource.
type SecurityAgentSkillType string

// List of SecurityAgentSkillType.
const (
	SECURITYAGENTSKILLTYPE_SKILLS SecurityAgentSkillType = "skills"
)

var allowedSecurityAgentSkillTypeEnumValues = []SecurityAgentSkillType{
	SECURITYAGENTSKILLTYPE_SKILLS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSkillType) GetAllowedValues() []SecurityAgentSkillType {
	return allowedSecurityAgentSkillTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSkillType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSkillType(value)
	return nil
}

// NewSecurityAgentSkillTypeFromValue returns a pointer to a valid SecurityAgentSkillType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSkillTypeFromValue(v string) (*SecurityAgentSkillType, error) {
	ev := SecurityAgentSkillType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSkillType: valid values are %v", v, allowedSecurityAgentSkillTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSkillType) IsValid() bool {
	for _, existing := range allowedSecurityAgentSkillTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSkillType value.
func (v SecurityAgentSkillType) Ptr() *SecurityAgentSkillType {
	return &v
}
