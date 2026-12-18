// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleFailureReason The failure category. `rule_configuration` means the rule, or the dataset it references, can't run as written. `query_result_too_large` means the query result is too large. `internal_error` means an internal error occurred, usually temporary. `unknown` means the failure details are unavailable, for example because they aged out of the history.
type SecurityMonitoringScheduledRuleFailureReason string

// List of SecurityMonitoringScheduledRuleFailureReason.
const (
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_RULE_CONFIGURATION     SecurityMonitoringScheduledRuleFailureReason = "rule_configuration"
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_QUERY_RESULT_TOO_LARGE SecurityMonitoringScheduledRuleFailureReason = "query_result_too_large"
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_INTERNAL_ERROR         SecurityMonitoringScheduledRuleFailureReason = "internal_error"
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_UNKNOWN                SecurityMonitoringScheduledRuleFailureReason = "unknown"
)

var allowedSecurityMonitoringScheduledRuleFailureReasonEnumValues = []SecurityMonitoringScheduledRuleFailureReason{
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_RULE_CONFIGURATION,
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_QUERY_RESULT_TOO_LARGE,
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_INTERNAL_ERROR,
	SECURITYMONITORINGSCHEDULEDRULEFAILUREREASON_UNKNOWN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringScheduledRuleFailureReason) GetAllowedValues() []SecurityMonitoringScheduledRuleFailureReason {
	return allowedSecurityMonitoringScheduledRuleFailureReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringScheduledRuleFailureReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringScheduledRuleFailureReason(value)
	return nil
}

// NewSecurityMonitoringScheduledRuleFailureReasonFromValue returns a pointer to a valid SecurityMonitoringScheduledRuleFailureReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringScheduledRuleFailureReasonFromValue(v string) (*SecurityMonitoringScheduledRuleFailureReason, error) {
	ev := SecurityMonitoringScheduledRuleFailureReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringScheduledRuleFailureReason: valid values are %v", v, allowedSecurityMonitoringScheduledRuleFailureReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringScheduledRuleFailureReason) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringScheduledRuleFailureReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringScheduledRuleFailureReason value.
func (v SecurityMonitoringScheduledRuleFailureReason) Ptr() *SecurityMonitoringScheduledRuleFailureReason {
	return &v
}
