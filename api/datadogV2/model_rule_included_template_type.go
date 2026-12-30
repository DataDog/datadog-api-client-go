// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedTemplateType The JSON:API type for a built-in rule template.
type RuleIncludedTemplateType string

// List of RuleIncludedTemplateType.
const (
	RULEINCLUDEDTEMPLATETYPE_TEMPLATE RuleIncludedTemplateType = "template"
)

var allowedRuleIncludedTemplateTypeEnumValues = []RuleIncludedTemplateType{
	RULEINCLUDEDTEMPLATETYPE_TEMPLATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RuleIncludedTemplateType) GetAllowedValues() []RuleIncludedTemplateType {
	return allowedRuleIncludedTemplateTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RuleIncludedTemplateType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RuleIncludedTemplateType(value)
	return nil
}

// NewRuleIncludedTemplateTypeFromValue returns a pointer to a valid RuleIncludedTemplateType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRuleIncludedTemplateTypeFromValue(v string) (*RuleIncludedTemplateType, error) {
	ev := RuleIncludedTemplateType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RuleIncludedTemplateType: valid values are %v", v, allowedRuleIncludedTemplateTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RuleIncludedTemplateType) IsValid() bool {
	for _, existing := range allowedRuleIncludedTemplateTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RuleIncludedTemplateType value.
func (v RuleIncludedTemplateType) Ptr() *RuleIncludedTemplateType {
	return &v
}
