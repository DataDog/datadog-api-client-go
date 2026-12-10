// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHygieneActionType A hygiene action on a rule.
// - `MUTED`: overrides the rule's health status for 30 days.
// - `ACK`: overrides the rule's health status until the rule's detection logic changes and the rule has health data for the new version. Updates that only change the rule's name, message, tags, or notifications do not end an `ACK`.
// - `NO_ACTION`: clears any previous override.
type SecurityMonitoringRuleHygieneActionType string

// List of SecurityMonitoringRuleHygieneActionType.
const (
	SECURITYMONITORINGRULEHYGIENEACTIONTYPE_MUTED     SecurityMonitoringRuleHygieneActionType = "MUTED"
	SECURITYMONITORINGRULEHYGIENEACTIONTYPE_ACK       SecurityMonitoringRuleHygieneActionType = "ACK"
	SECURITYMONITORINGRULEHYGIENEACTIONTYPE_NO_ACTION SecurityMonitoringRuleHygieneActionType = "NO_ACTION"
)

var allowedSecurityMonitoringRuleHygieneActionTypeEnumValues = []SecurityMonitoringRuleHygieneActionType{
	SECURITYMONITORINGRULEHYGIENEACTIONTYPE_MUTED,
	SECURITYMONITORINGRULEHYGIENEACTIONTYPE_ACK,
	SECURITYMONITORINGRULEHYGIENEACTIONTYPE_NO_ACTION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringRuleHygieneActionType) GetAllowedValues() []SecurityMonitoringRuleHygieneActionType {
	return allowedSecurityMonitoringRuleHygieneActionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringRuleHygieneActionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringRuleHygieneActionType(value)
	return nil
}

// NewSecurityMonitoringRuleHygieneActionTypeFromValue returns a pointer to a valid SecurityMonitoringRuleHygieneActionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringRuleHygieneActionTypeFromValue(v string) (*SecurityMonitoringRuleHygieneActionType, error) {
	ev := SecurityMonitoringRuleHygieneActionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringRuleHygieneActionType: valid values are %v", v, allowedSecurityMonitoringRuleHygieneActionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringRuleHygieneActionType) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringRuleHygieneActionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringRuleHygieneActionType value.
func (v SecurityMonitoringRuleHygieneActionType) Ptr() *SecurityMonitoringRuleHygieneActionType {
	return &v
}
