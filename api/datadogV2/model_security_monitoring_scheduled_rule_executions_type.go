// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleExecutionsType The scheduled rule executions resource type.
type SecurityMonitoringScheduledRuleExecutionsType string

// List of SecurityMonitoringScheduledRuleExecutionsType.
const (
	SECURITYMONITORINGSCHEDULEDRULEEXECUTIONSTYPE_SCHEDULED_RULE_EXECUTIONS SecurityMonitoringScheduledRuleExecutionsType = "scheduled_rule_executions"
)

var allowedSecurityMonitoringScheduledRuleExecutionsTypeEnumValues = []SecurityMonitoringScheduledRuleExecutionsType{
	SECURITYMONITORINGSCHEDULEDRULEEXECUTIONSTYPE_SCHEDULED_RULE_EXECUTIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringScheduledRuleExecutionsType) GetAllowedValues() []SecurityMonitoringScheduledRuleExecutionsType {
	return allowedSecurityMonitoringScheduledRuleExecutionsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringScheduledRuleExecutionsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringScheduledRuleExecutionsType(value)
	return nil
}

// NewSecurityMonitoringScheduledRuleExecutionsTypeFromValue returns a pointer to a valid SecurityMonitoringScheduledRuleExecutionsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringScheduledRuleExecutionsTypeFromValue(v string) (*SecurityMonitoringScheduledRuleExecutionsType, error) {
	ev := SecurityMonitoringScheduledRuleExecutionsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringScheduledRuleExecutionsType: valid values are %v", v, allowedSecurityMonitoringScheduledRuleExecutionsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringScheduledRuleExecutionsType) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringScheduledRuleExecutionsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringScheduledRuleExecutionsType value.
func (v SecurityMonitoringScheduledRuleExecutionsType) Ptr() *SecurityMonitoringScheduledRuleExecutionsType {
	return &v
}
