// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentMinimumSeverity The lowest signal severity that Bits Security Analyst investigates automatically. It is `medium` until the
// organization changes it, and goes back to `medium` when Bits Security Analyst is turned off. It does not turn
// on any detection rule: a lower severity adds investigations only for rules that Bits Security Analyst is
// already turned on for. The query filter and the supported sources still apply. It does not apply to
// investigations started by a person or through the API.
type SecurityAgentMinimumSeverity string

// List of SecurityAgentMinimumSeverity.
const (
	SECURITYAGENTMINIMUMSEVERITY_INFO     SecurityAgentMinimumSeverity = "info"
	SECURITYAGENTMINIMUMSEVERITY_LOW      SecurityAgentMinimumSeverity = "low"
	SECURITYAGENTMINIMUMSEVERITY_MEDIUM   SecurityAgentMinimumSeverity = "medium"
	SECURITYAGENTMINIMUMSEVERITY_HIGH     SecurityAgentMinimumSeverity = "high"
	SECURITYAGENTMINIMUMSEVERITY_CRITICAL SecurityAgentMinimumSeverity = "critical"
)

var allowedSecurityAgentMinimumSeverityEnumValues = []SecurityAgentMinimumSeverity{
	SECURITYAGENTMINIMUMSEVERITY_INFO,
	SECURITYAGENTMINIMUMSEVERITY_LOW,
	SECURITYAGENTMINIMUMSEVERITY_MEDIUM,
	SECURITYAGENTMINIMUMSEVERITY_HIGH,
	SECURITYAGENTMINIMUMSEVERITY_CRITICAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentMinimumSeverity) GetAllowedValues() []SecurityAgentMinimumSeverity {
	return allowedSecurityAgentMinimumSeverityEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentMinimumSeverity) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentMinimumSeverity(value)
	return nil
}

// NewSecurityAgentMinimumSeverityFromValue returns a pointer to a valid SecurityAgentMinimumSeverity
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentMinimumSeverityFromValue(v string) (*SecurityAgentMinimumSeverity, error) {
	ev := SecurityAgentMinimumSeverity(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentMinimumSeverity: valid values are %v", v, allowedSecurityAgentMinimumSeverityEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentMinimumSeverity) IsValid() bool {
	for _, existing := range allowedSecurityAgentMinimumSeverityEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentMinimumSeverity value.
func (v SecurityAgentMinimumSeverity) Ptr() *SecurityAgentMinimumSeverity {
	return &v
}
