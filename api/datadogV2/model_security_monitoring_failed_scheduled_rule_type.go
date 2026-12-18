// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringFailedScheduledRuleType The failing scheduled rule resource type.
type SecurityMonitoringFailedScheduledRuleType string

// List of SecurityMonitoringFailedScheduledRuleType.
const (
	SECURITYMONITORINGFAILEDSCHEDULEDRULETYPE_FAILED_SCHEDULED_RULE SecurityMonitoringFailedScheduledRuleType = "failed_scheduled_rule"
)

var allowedSecurityMonitoringFailedScheduledRuleTypeEnumValues = []SecurityMonitoringFailedScheduledRuleType{
	SECURITYMONITORINGFAILEDSCHEDULEDRULETYPE_FAILED_SCHEDULED_RULE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringFailedScheduledRuleType) GetAllowedValues() []SecurityMonitoringFailedScheduledRuleType {
	return allowedSecurityMonitoringFailedScheduledRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringFailedScheduledRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringFailedScheduledRuleType(value)
	return nil
}

// NewSecurityMonitoringFailedScheduledRuleTypeFromValue returns a pointer to a valid SecurityMonitoringFailedScheduledRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringFailedScheduledRuleTypeFromValue(v string) (*SecurityMonitoringFailedScheduledRuleType, error) {
	ev := SecurityMonitoringFailedScheduledRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringFailedScheduledRuleType: valid values are %v", v, allowedSecurityMonitoringFailedScheduledRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringFailedScheduledRuleType) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringFailedScheduledRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringFailedScheduledRuleType value.
func (v SecurityMonitoringFailedScheduledRuleType) Ptr() *SecurityMonitoringFailedScheduledRuleType {
	return &v
}
