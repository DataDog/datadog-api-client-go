// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedEntityScopeType The JSON:API type for a legacy rule scope.
type RuleIncludedEntityScopeType string

// List of RuleIncludedEntityScopeType.
const (
	RULEINCLUDEDENTITYSCOPETYPE_ENTITY_SCOPE RuleIncludedEntityScopeType = "entity-scope"
)

var allowedRuleIncludedEntityScopeTypeEnumValues = []RuleIncludedEntityScopeType{
	RULEINCLUDEDENTITYSCOPETYPE_ENTITY_SCOPE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RuleIncludedEntityScopeType) GetAllowedValues() []RuleIncludedEntityScopeType {
	return allowedRuleIncludedEntityScopeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RuleIncludedEntityScopeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RuleIncludedEntityScopeType(value)
	return nil
}

// NewRuleIncludedEntityScopeTypeFromValue returns a pointer to a valid RuleIncludedEntityScopeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRuleIncludedEntityScopeTypeFromValue(v string) (*RuleIncludedEntityScopeType, error) {
	ev := RuleIncludedEntityScopeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RuleIncludedEntityScopeType: valid values are %v", v, allowedRuleIncludedEntityScopeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RuleIncludedEntityScopeType) IsValid() bool {
	for _, existing := range allowedRuleIncludedEntityScopeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RuleIncludedEntityScopeType value.
func (v RuleIncludedEntityScopeType) Ptr() *RuleIncludedEntityScopeType {
	return &v
}
