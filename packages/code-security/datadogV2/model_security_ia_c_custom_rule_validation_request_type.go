// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleValidationRequestType The type of the request. The value is always `iac_custom_rule_validation_request`.
type SecurityIaCCustomRuleValidationRequestType string

// List of SecurityIaCCustomRuleValidationRequestType.
const (
	SECURITYIACCUSTOMRULEVALIDATIONREQUESTTYPE_IAC_CUSTOM_RULE_VALIDATION_REQUEST SecurityIaCCustomRuleValidationRequestType = "iac_custom_rule_validation_request"
)

var allowedSecurityIaCCustomRuleValidationRequestTypeEnumValues = []SecurityIaCCustomRuleValidationRequestType{
	SECURITYIACCUSTOMRULEVALIDATIONREQUESTTYPE_IAC_CUSTOM_RULE_VALIDATION_REQUEST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityIaCCustomRuleValidationRequestType) GetAllowedValues() []SecurityIaCCustomRuleValidationRequestType {
	return allowedSecurityIaCCustomRuleValidationRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityIaCCustomRuleValidationRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityIaCCustomRuleValidationRequestType(value)
	return nil
}

// NewSecurityIaCCustomRuleValidationRequestTypeFromValue returns a pointer to a valid SecurityIaCCustomRuleValidationRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityIaCCustomRuleValidationRequestTypeFromValue(v string) (*SecurityIaCCustomRuleValidationRequestType, error) {
	ev := SecurityIaCCustomRuleValidationRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityIaCCustomRuleValidationRequestType: valid values are %v", v, allowedSecurityIaCCustomRuleValidationRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityIaCCustomRuleValidationRequestType) IsValid() bool {
	for _, existing := range allowedSecurityIaCCustomRuleValidationRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityIaCCustomRuleValidationRequestType value.
func (v SecurityIaCCustomRuleValidationRequestType) Ptr() *SecurityIaCCustomRuleValidationRequestType {
	return &v
}
