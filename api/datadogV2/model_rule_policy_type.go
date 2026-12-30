// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RulePolicyType How the rule is evaluated. `ddsql` evaluates the DDSQL query in `policy_definition`. `manual` takes its outcomes from a linked workflow or from the outcomes API, and must be sent without `policy_definition`.
// `policy_type` and `policy_definition` go together: send both for a `ddsql` rule, and an invalid query returns 400.
// On create, only `ddsql` is accepted. To create a manual rule, omit `policy_type` and `policy_definition`.
// On update, omitting both keeps the stored policy, and `manual` removes the DDSQL query.
type RulePolicyType string

// List of RulePolicyType.
const (
	RULEPOLICYTYPE_DDSQL  RulePolicyType = "ddsql"
	RULEPOLICYTYPE_MANUAL RulePolicyType = "manual"
)

var allowedRulePolicyTypeEnumValues = []RulePolicyType{
	RULEPOLICYTYPE_DDSQL,
	RULEPOLICYTYPE_MANUAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RulePolicyType) GetAllowedValues() []RulePolicyType {
	return allowedRulePolicyTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RulePolicyType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RulePolicyType(value)
	return nil
}

// NewRulePolicyTypeFromValue returns a pointer to a valid RulePolicyType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRulePolicyTypeFromValue(v string) (*RulePolicyType, error) {
	ev := RulePolicyType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RulePolicyType: valid values are %v", v, allowedRulePolicyTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RulePolicyType) IsValid() bool {
	for _, existing := range allowedRulePolicyTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RulePolicyType value.
func (v RulePolicyType) Ptr() *RulePolicyType {
	return &v
}
