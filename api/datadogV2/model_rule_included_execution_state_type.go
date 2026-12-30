// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedExecutionStateType The JSON:API type for a rule execution state.
type RuleIncludedExecutionStateType string

// List of RuleIncludedExecutionStateType.
const (
	RULEINCLUDEDEXECUTIONSTATETYPE_EXECUTION_STATE RuleIncludedExecutionStateType = "execution_state"
)

var allowedRuleIncludedExecutionStateTypeEnumValues = []RuleIncludedExecutionStateType{
	RULEINCLUDEDEXECUTIONSTATETYPE_EXECUTION_STATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RuleIncludedExecutionStateType) GetAllowedValues() []RuleIncludedExecutionStateType {
	return allowedRuleIncludedExecutionStateTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RuleIncludedExecutionStateType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RuleIncludedExecutionStateType(value)
	return nil
}

// NewRuleIncludedExecutionStateTypeFromValue returns a pointer to a valid RuleIncludedExecutionStateType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRuleIncludedExecutionStateTypeFromValue(v string) (*RuleIncludedExecutionStateType, error) {
	ev := RuleIncludedExecutionStateType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RuleIncludedExecutionStateType: valid values are %v", v, allowedRuleIncludedExecutionStateTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RuleIncludedExecutionStateType) IsValid() bool {
	for _, existing := range allowedRuleIncludedExecutionStateTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RuleIncludedExecutionStateType value.
func (v RuleIncludedExecutionStateType) Ptr() *RuleIncludedExecutionStateType {
	return &v
}
