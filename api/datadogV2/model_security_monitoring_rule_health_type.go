// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthType The rule health resource type. The value is always `rule_health`.
type SecurityMonitoringRuleHealthType string

// List of SecurityMonitoringRuleHealthType.
const (
	SECURITYMONITORINGRULEHEALTHTYPE_RULE_HEALTH SecurityMonitoringRuleHealthType = "rule_health"
)

var allowedSecurityMonitoringRuleHealthTypeEnumValues = []SecurityMonitoringRuleHealthType{
	SECURITYMONITORINGRULEHEALTHTYPE_RULE_HEALTH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringRuleHealthType) GetAllowedValues() []SecurityMonitoringRuleHealthType {
	return allowedSecurityMonitoringRuleHealthTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringRuleHealthType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringRuleHealthType(value)
	return nil
}

// NewSecurityMonitoringRuleHealthTypeFromValue returns a pointer to a valid SecurityMonitoringRuleHealthType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringRuleHealthTypeFromValue(v string) (*SecurityMonitoringRuleHealthType, error) {
	ev := SecurityMonitoringRuleHealthType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringRuleHealthType: valid values are %v", v, allowedSecurityMonitoringRuleHealthTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringRuleHealthType) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringRuleHealthTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringRuleHealthType value.
func (v SecurityMonitoringRuleHealthType) Ptr() *SecurityMonitoringRuleHealthType {
	return &v
}
