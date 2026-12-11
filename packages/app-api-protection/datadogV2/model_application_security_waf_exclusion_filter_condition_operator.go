// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafExclusionFilterConditionOperator The operator used to match the condition inputs. Exclusion filter conditions only use `inputs`, `regex`, `list`, and `options`, so operators that need a value to compare against are not available.
type ApplicationSecurityWafExclusionFilterConditionOperator string

// List of ApplicationSecurityWafExclusionFilterConditionOperator.
const (
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_MATCH_REGEX      ApplicationSecurityWafExclusionFilterConditionOperator = "match_regex"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_MATCH_REGEX  ApplicationSecurityWafExclusionFilterConditionOperator = "!match_regex"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_PHRASE_MATCH     ApplicationSecurityWafExclusionFilterConditionOperator = "phrase_match"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_PHRASE_MATCH ApplicationSecurityWafExclusionFilterConditionOperator = "!phrase_match"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_EXACT_MATCH      ApplicationSecurityWafExclusionFilterConditionOperator = "exact_match"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_EXACT_MATCH  ApplicationSecurityWafExclusionFilterConditionOperator = "!exact_match"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_IP_MATCH         ApplicationSecurityWafExclusionFilterConditionOperator = "ip_match"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_IP_MATCH     ApplicationSecurityWafExclusionFilterConditionOperator = "!ip_match"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_IS_XSS           ApplicationSecurityWafExclusionFilterConditionOperator = "is_xss"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_IS_SQLI          ApplicationSecurityWafExclusionFilterConditionOperator = "is_sqli"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_EXISTS           ApplicationSecurityWafExclusionFilterConditionOperator = "exists"
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_EXISTS       ApplicationSecurityWafExclusionFilterConditionOperator = "!exists"
)

var allowedApplicationSecurityWafExclusionFilterConditionOperatorEnumValues = []ApplicationSecurityWafExclusionFilterConditionOperator{
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_MATCH_REGEX,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_MATCH_REGEX,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_PHRASE_MATCH,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_PHRASE_MATCH,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_EXACT_MATCH,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_EXACT_MATCH,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_IP_MATCH,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_IP_MATCH,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_IS_XSS,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_IS_SQLI,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_EXISTS,
	APPLICATIONSECURITYWAFEXCLUSIONFILTERCONDITIONOPERATOR_NOT_EXISTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ApplicationSecurityWafExclusionFilterConditionOperator) GetAllowedValues() []ApplicationSecurityWafExclusionFilterConditionOperator {
	return allowedApplicationSecurityWafExclusionFilterConditionOperatorEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ApplicationSecurityWafExclusionFilterConditionOperator) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ApplicationSecurityWafExclusionFilterConditionOperator(value)
	return nil
}

// NewApplicationSecurityWafExclusionFilterConditionOperatorFromValue returns a pointer to a valid ApplicationSecurityWafExclusionFilterConditionOperator
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewApplicationSecurityWafExclusionFilterConditionOperatorFromValue(v string) (*ApplicationSecurityWafExclusionFilterConditionOperator, error) {
	ev := ApplicationSecurityWafExclusionFilterConditionOperator(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ApplicationSecurityWafExclusionFilterConditionOperator: valid values are %v", v, allowedApplicationSecurityWafExclusionFilterConditionOperatorEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ApplicationSecurityWafExclusionFilterConditionOperator) IsValid() bool {
	for _, existing := range allowedApplicationSecurityWafExclusionFilterConditionOperatorEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApplicationSecurityWafExclusionFilterConditionOperator value.
func (v ApplicationSecurityWafExclusionFilterConditionOperator) Ptr() *ApplicationSecurityWafExclusionFilterConditionOperator {
	return &v
}
