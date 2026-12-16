// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSkillStatus The status of a skill. Bits Security Analyst follows `enabled` skills only. These operations only
// ever return `enabled` or `disabled`: entries awaiting review in Datadog never appear in them.
type SecurityAgentSkillStatus string

// List of SecurityAgentSkillStatus.
const (
	SECURITYAGENTSKILLSTATUS_ENABLED  SecurityAgentSkillStatus = "enabled"
	SECURITYAGENTSKILLSTATUS_DISABLED SecurityAgentSkillStatus = "disabled"
)

var allowedSecurityAgentSkillStatusEnumValues = []SecurityAgentSkillStatus{
	SECURITYAGENTSKILLSTATUS_ENABLED,
	SECURITYAGENTSKILLSTATUS_DISABLED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSkillStatus) GetAllowedValues() []SecurityAgentSkillStatus {
	return allowedSecurityAgentSkillStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSkillStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSkillStatus(value)
	return nil
}

// NewSecurityAgentSkillStatusFromValue returns a pointer to a valid SecurityAgentSkillStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSkillStatusFromValue(v string) (*SecurityAgentSkillStatus, error) {
	ev := SecurityAgentSkillStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSkillStatus: valid values are %v", v, allowedSecurityAgentSkillStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSkillStatus) IsValid() bool {
	for _, existing := range allowedSecurityAgentSkillStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSkillStatus value.
func (v SecurityAgentSkillStatus) Ptr() *SecurityAgentSkillStatus {
	return &v
}
