// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthFieldPresenceStatus The presence status of a field.
// - `MONITORING`: no issue was found with the field.
// - `DRIFTING`: the field's log volume drifted from its baseline.
// - `TRAILING_SILENCE`: the field stopped appearing in recent logs.
// - `NO_MATCHES`: the field did not appear in any log of the period.
// - `UNSUPPORTED`: the field has no presence data.
type SecurityMonitoringRuleHealthFieldPresenceStatus string

// List of SecurityMonitoringRuleHealthFieldPresenceStatus.
const (
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_MONITORING       SecurityMonitoringRuleHealthFieldPresenceStatus = "MONITORING"
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_DRIFTING         SecurityMonitoringRuleHealthFieldPresenceStatus = "DRIFTING"
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_TRAILING_SILENCE SecurityMonitoringRuleHealthFieldPresenceStatus = "TRAILING_SILENCE"
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_NO_MATCHES       SecurityMonitoringRuleHealthFieldPresenceStatus = "NO_MATCHES"
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_UNSUPPORTED      SecurityMonitoringRuleHealthFieldPresenceStatus = "UNSUPPORTED"
)

var allowedSecurityMonitoringRuleHealthFieldPresenceStatusEnumValues = []SecurityMonitoringRuleHealthFieldPresenceStatus{
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_MONITORING,
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_DRIFTING,
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_TRAILING_SILENCE,
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_NO_MATCHES,
	SECURITYMONITORINGRULEHEALTHFIELDPRESENCESTATUS_UNSUPPORTED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringRuleHealthFieldPresenceStatus) GetAllowedValues() []SecurityMonitoringRuleHealthFieldPresenceStatus {
	return allowedSecurityMonitoringRuleHealthFieldPresenceStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringRuleHealthFieldPresenceStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringRuleHealthFieldPresenceStatus(value)
	return nil
}

// NewSecurityMonitoringRuleHealthFieldPresenceStatusFromValue returns a pointer to a valid SecurityMonitoringRuleHealthFieldPresenceStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringRuleHealthFieldPresenceStatusFromValue(v string) (*SecurityMonitoringRuleHealthFieldPresenceStatus, error) {
	ev := SecurityMonitoringRuleHealthFieldPresenceStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringRuleHealthFieldPresenceStatus: valid values are %v", v, allowedSecurityMonitoringRuleHealthFieldPresenceStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringRuleHealthFieldPresenceStatus) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringRuleHealthFieldPresenceStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringRuleHealthFieldPresenceStatus value.
func (v SecurityMonitoringRuleHealthFieldPresenceStatus) Ptr() *SecurityMonitoringRuleHealthFieldPresenceStatus {
	return &v
}
