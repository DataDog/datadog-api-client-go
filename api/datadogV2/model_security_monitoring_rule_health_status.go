// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthStatus The health status of a rule.
// - `UNSUPPORTED`: the rule has no health data.
// - `MONITORING`: no issue was found with the fields the rule relies on.
// - `NEEDS_ATTENTION`: one or more fields the rule relies on show an issue.
// - `MUTED`: a `MUTED` hygiene action overrides the status, for 30 days.
// - `ACK`: an `ACK` hygiene action overrides the status, until the rule's detection logic changes and the rule has health data for the new version. Updates that only change the rule's name, message, tags, or notifications do not end an `ACK`.
type SecurityMonitoringRuleHealthStatus string

// List of SecurityMonitoringRuleHealthStatus.
const (
	SECURITYMONITORINGRULEHEALTHSTATUS_UNSUPPORTED     SecurityMonitoringRuleHealthStatus = "UNSUPPORTED"
	SECURITYMONITORINGRULEHEALTHSTATUS_MONITORING      SecurityMonitoringRuleHealthStatus = "MONITORING"
	SECURITYMONITORINGRULEHEALTHSTATUS_NEEDS_ATTENTION SecurityMonitoringRuleHealthStatus = "NEEDS_ATTENTION"
	SECURITYMONITORINGRULEHEALTHSTATUS_MUTED           SecurityMonitoringRuleHealthStatus = "MUTED"
	SECURITYMONITORINGRULEHEALTHSTATUS_ACK             SecurityMonitoringRuleHealthStatus = "ACK"
)

var allowedSecurityMonitoringRuleHealthStatusEnumValues = []SecurityMonitoringRuleHealthStatus{
	SECURITYMONITORINGRULEHEALTHSTATUS_UNSUPPORTED,
	SECURITYMONITORINGRULEHEALTHSTATUS_MONITORING,
	SECURITYMONITORINGRULEHEALTHSTATUS_NEEDS_ATTENTION,
	SECURITYMONITORINGRULEHEALTHSTATUS_MUTED,
	SECURITYMONITORINGRULEHEALTHSTATUS_ACK,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringRuleHealthStatus) GetAllowedValues() []SecurityMonitoringRuleHealthStatus {
	return allowedSecurityMonitoringRuleHealthStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringRuleHealthStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringRuleHealthStatus(value)
	return nil
}

// NewSecurityMonitoringRuleHealthStatusFromValue returns a pointer to a valid SecurityMonitoringRuleHealthStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringRuleHealthStatusFromValue(v string) (*SecurityMonitoringRuleHealthStatus, error) {
	ev := SecurityMonitoringRuleHealthStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringRuleHealthStatus: valid values are %v", v, allowedSecurityMonitoringRuleHealthStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringRuleHealthStatus) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringRuleHealthStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringRuleHealthStatus value.
func (v SecurityMonitoringRuleHealthStatus) Ptr() *SecurityMonitoringRuleHealthStatus {
	return &v
}
