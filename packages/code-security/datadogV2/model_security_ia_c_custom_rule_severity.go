// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleSeverity The severity of the findings that the rule reports.
// - `critical`: The highest severity.
// - `high`: The second highest severity.
// - `medium`: The middle severity.
// - `low`: The second lowest severity.
// - `info`: The lowest severity, for informational findings.
type SecurityIaCCustomRuleSeverity string

// List of SecurityIaCCustomRuleSeverity.
const (
	SECURITYIACCUSTOMRULESEVERITY_CRITICAL SecurityIaCCustomRuleSeverity = "critical"
	SECURITYIACCUSTOMRULESEVERITY_HIGH     SecurityIaCCustomRuleSeverity = "high"
	SECURITYIACCUSTOMRULESEVERITY_MEDIUM   SecurityIaCCustomRuleSeverity = "medium"
	SECURITYIACCUSTOMRULESEVERITY_LOW      SecurityIaCCustomRuleSeverity = "low"
	SECURITYIACCUSTOMRULESEVERITY_INFO     SecurityIaCCustomRuleSeverity = "info"
)

var allowedSecurityIaCCustomRuleSeverityEnumValues = []SecurityIaCCustomRuleSeverity{
	SECURITYIACCUSTOMRULESEVERITY_CRITICAL,
	SECURITYIACCUSTOMRULESEVERITY_HIGH,
	SECURITYIACCUSTOMRULESEVERITY_MEDIUM,
	SECURITYIACCUSTOMRULESEVERITY_LOW,
	SECURITYIACCUSTOMRULESEVERITY_INFO,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityIaCCustomRuleSeverity) GetAllowedValues() []SecurityIaCCustomRuleSeverity {
	return allowedSecurityIaCCustomRuleSeverityEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityIaCCustomRuleSeverity) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityIaCCustomRuleSeverity(value)
	return nil
}

// NewSecurityIaCCustomRuleSeverityFromValue returns a pointer to a valid SecurityIaCCustomRuleSeverity
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityIaCCustomRuleSeverityFromValue(v string) (*SecurityIaCCustomRuleSeverity, error) {
	ev := SecurityIaCCustomRuleSeverity(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityIaCCustomRuleSeverity: valid values are %v", v, allowedSecurityIaCCustomRuleSeverityEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityIaCCustomRuleSeverity) IsValid() bool {
	for _, existing := range allowedSecurityIaCCustomRuleSeverityEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityIaCCustomRuleSeverity value.
func (v SecurityIaCCustomRuleSeverity) Ptr() *SecurityIaCCustomRuleSeverity {
	return &v
}
