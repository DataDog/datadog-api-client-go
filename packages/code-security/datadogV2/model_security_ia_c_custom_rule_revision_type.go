// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleRevisionType The type of the resource. The value is always `iac_custom_rule_revisions`.
type SecurityIaCCustomRuleRevisionType string

// List of SecurityIaCCustomRuleRevisionType.
const (
	SECURITYIACCUSTOMRULEREVISIONTYPE_IAC_CUSTOM_RULE_REVISIONS SecurityIaCCustomRuleRevisionType = "iac_custom_rule_revisions"
)

var allowedSecurityIaCCustomRuleRevisionTypeEnumValues = []SecurityIaCCustomRuleRevisionType{
	SECURITYIACCUSTOMRULEREVISIONTYPE_IAC_CUSTOM_RULE_REVISIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityIaCCustomRuleRevisionType) GetAllowedValues() []SecurityIaCCustomRuleRevisionType {
	return allowedSecurityIaCCustomRuleRevisionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityIaCCustomRuleRevisionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityIaCCustomRuleRevisionType(value)
	return nil
}

// NewSecurityIaCCustomRuleRevisionTypeFromValue returns a pointer to a valid SecurityIaCCustomRuleRevisionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityIaCCustomRuleRevisionTypeFromValue(v string) (*SecurityIaCCustomRuleRevisionType, error) {
	ev := SecurityIaCCustomRuleRevisionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityIaCCustomRuleRevisionType: valid values are %v", v, allowedSecurityIaCCustomRuleRevisionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityIaCCustomRuleRevisionType) IsValid() bool {
	for _, existing := range allowedSecurityIaCCustomRuleRevisionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityIaCCustomRuleRevisionType value.
func (v SecurityIaCCustomRuleRevisionType) Ptr() *SecurityIaCCustomRuleRevisionType {
	return &v
}
