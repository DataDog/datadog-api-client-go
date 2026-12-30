// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScorecardIncludedPolicyScopeType The JSON:API type for a policy scope.
type ScorecardIncludedPolicyScopeType string

// List of ScorecardIncludedPolicyScopeType.
const (
	SCORECARDINCLUDEDPOLICYSCOPETYPE_POLICY_SCOPE ScorecardIncludedPolicyScopeType = "policy-scope"
)

var allowedScorecardIncludedPolicyScopeTypeEnumValues = []ScorecardIncludedPolicyScopeType{
	SCORECARDINCLUDEDPOLICYSCOPETYPE_POLICY_SCOPE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ScorecardIncludedPolicyScopeType) GetAllowedValues() []ScorecardIncludedPolicyScopeType {
	return allowedScorecardIncludedPolicyScopeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ScorecardIncludedPolicyScopeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ScorecardIncludedPolicyScopeType(value)
	return nil
}

// NewScorecardIncludedPolicyScopeTypeFromValue returns a pointer to a valid ScorecardIncludedPolicyScopeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewScorecardIncludedPolicyScopeTypeFromValue(v string) (*ScorecardIncludedPolicyScopeType, error) {
	ev := ScorecardIncludedPolicyScopeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ScorecardIncludedPolicyScopeType: valid values are %v", v, allowedScorecardIncludedPolicyScopeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ScorecardIncludedPolicyScopeType) IsValid() bool {
	for _, existing := range allowedScorecardIncludedPolicyScopeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ScorecardIncludedPolicyScopeType value.
func (v ScorecardIncludedPolicyScopeType) Ptr() *ScorecardIncludedPolicyScopeType {
	return &v
}
