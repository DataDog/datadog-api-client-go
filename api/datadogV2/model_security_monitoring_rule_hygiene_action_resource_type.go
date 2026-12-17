// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHygieneActionResourceType The rule hygiene action resource type. The value is always `rule_hygiene_action`.
type SecurityMonitoringRuleHygieneActionResourceType string

// List of SecurityMonitoringRuleHygieneActionResourceType.
const (
	SECURITYMONITORINGRULEHYGIENEACTIONRESOURCETYPE_RULE_HYGIENE_ACTION SecurityMonitoringRuleHygieneActionResourceType = "rule_hygiene_action"
)

var allowedSecurityMonitoringRuleHygieneActionResourceTypeEnumValues = []SecurityMonitoringRuleHygieneActionResourceType{
	SECURITYMONITORINGRULEHYGIENEACTIONRESOURCETYPE_RULE_HYGIENE_ACTION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringRuleHygieneActionResourceType) GetAllowedValues() []SecurityMonitoringRuleHygieneActionResourceType {
	return allowedSecurityMonitoringRuleHygieneActionResourceTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringRuleHygieneActionResourceType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringRuleHygieneActionResourceType(value)
	return nil
}

// NewSecurityMonitoringRuleHygieneActionResourceTypeFromValue returns a pointer to a valid SecurityMonitoringRuleHygieneActionResourceType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringRuleHygieneActionResourceTypeFromValue(v string) (*SecurityMonitoringRuleHygieneActionResourceType, error) {
	ev := SecurityMonitoringRuleHygieneActionResourceType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringRuleHygieneActionResourceType: valid values are %v", v, allowedSecurityMonitoringRuleHygieneActionResourceTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringRuleHygieneActionResourceType) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringRuleHygieneActionResourceTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringRuleHygieneActionResourceType value.
func (v SecurityMonitoringRuleHygieneActionResourceType) Ptr() *SecurityMonitoringRuleHygieneActionResourceType {
	return &v
}
