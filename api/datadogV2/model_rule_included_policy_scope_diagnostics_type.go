// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedPolicyScopeDiagnosticsType The JSON:API type for rule policy scope diagnostics.
type RuleIncludedPolicyScopeDiagnosticsType string

// List of RuleIncludedPolicyScopeDiagnosticsType.
const (
	RULEINCLUDEDPOLICYSCOPEDIAGNOSTICSTYPE_POLICY_SCOPE_DIAGNOSTICS RuleIncludedPolicyScopeDiagnosticsType = "policy-scope-diagnostics"
)

var allowedRuleIncludedPolicyScopeDiagnosticsTypeEnumValues = []RuleIncludedPolicyScopeDiagnosticsType{
	RULEINCLUDEDPOLICYSCOPEDIAGNOSTICSTYPE_POLICY_SCOPE_DIAGNOSTICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RuleIncludedPolicyScopeDiagnosticsType) GetAllowedValues() []RuleIncludedPolicyScopeDiagnosticsType {
	return allowedRuleIncludedPolicyScopeDiagnosticsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RuleIncludedPolicyScopeDiagnosticsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RuleIncludedPolicyScopeDiagnosticsType(value)
	return nil
}

// NewRuleIncludedPolicyScopeDiagnosticsTypeFromValue returns a pointer to a valid RuleIncludedPolicyScopeDiagnosticsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRuleIncludedPolicyScopeDiagnosticsTypeFromValue(v string) (*RuleIncludedPolicyScopeDiagnosticsType, error) {
	ev := RuleIncludedPolicyScopeDiagnosticsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RuleIncludedPolicyScopeDiagnosticsType: valid values are %v", v, allowedRuleIncludedPolicyScopeDiagnosticsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RuleIncludedPolicyScopeDiagnosticsType) IsValid() bool {
	for _, existing := range allowedRuleIncludedPolicyScopeDiagnosticsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RuleIncludedPolicyScopeDiagnosticsType value.
func (v RuleIncludedPolicyScopeDiagnosticsType) Ptr() *RuleIncludedPolicyScopeDiagnosticsType {
	return &v
}
