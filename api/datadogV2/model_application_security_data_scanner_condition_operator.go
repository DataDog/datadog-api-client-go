// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerConditionOperator The operator used to match the parameter name (`key`) or value (`value`) of an API request or response.
//   - `match_regex`: matches when the regular expression in `parameters.regex` matches.
//   - `match_regex_with_checksum`: matches when the regular expression in `parameters.regex` matches
//     and the match also passes a checksum validation.
//   - `phrase_match`: matches when one of the phrases in `parameters.list` is found.
//   - `exact_match`: matches when the scanned string is exactly one of the strings in `parameters.list`.
type ApplicationSecurityDataScannerConditionOperator string

// List of ApplicationSecurityDataScannerConditionOperator.
const (
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_MATCH_REGEX               ApplicationSecurityDataScannerConditionOperator = "match_regex"
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_MATCH_REGEX_WITH_CHECKSUM ApplicationSecurityDataScannerConditionOperator = "match_regex_with_checksum"
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_PHRASE_MATCH              ApplicationSecurityDataScannerConditionOperator = "phrase_match"
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_EXACT_MATCH               ApplicationSecurityDataScannerConditionOperator = "exact_match"
)

var allowedApplicationSecurityDataScannerConditionOperatorEnumValues = []ApplicationSecurityDataScannerConditionOperator{
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_MATCH_REGEX,
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_MATCH_REGEX_WITH_CHECKSUM,
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_PHRASE_MATCH,
	APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_EXACT_MATCH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ApplicationSecurityDataScannerConditionOperator) GetAllowedValues() []ApplicationSecurityDataScannerConditionOperator {
	return allowedApplicationSecurityDataScannerConditionOperatorEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ApplicationSecurityDataScannerConditionOperator) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ApplicationSecurityDataScannerConditionOperator(value)
	return nil
}

// NewApplicationSecurityDataScannerConditionOperatorFromValue returns a pointer to a valid ApplicationSecurityDataScannerConditionOperator
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewApplicationSecurityDataScannerConditionOperatorFromValue(v string) (*ApplicationSecurityDataScannerConditionOperator, error) {
	ev := ApplicationSecurityDataScannerConditionOperator(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ApplicationSecurityDataScannerConditionOperator: valid values are %v", v, allowedApplicationSecurityDataScannerConditionOperatorEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ApplicationSecurityDataScannerConditionOperator) IsValid() bool {
	for _, existing := range allowedApplicationSecurityDataScannerConditionOperatorEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApplicationSecurityDataScannerConditionOperator value.
func (v ApplicationSecurityDataScannerConditionOperator) Ptr() *ApplicationSecurityDataScannerConditionOperator {
	return &v
}
