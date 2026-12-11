// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByAutoResolveUndetectedRecommendationsReason Why the issue state changed.
type IssueStateChangeByAutoResolveUndetectedRecommendationsReason string

// List of IssueStateChangeByAutoResolveUndetectedRecommendationsReason.
const (
	ISSUESTATECHANGEBYAUTORESOLVEUNDETECTEDRECOMMENDATIONSREASON_AUTO_RESOLVE_UNDETECTED_RECOMMENDATIONS IssueStateChangeByAutoResolveUndetectedRecommendationsReason = "AUTO_RESOLVE_UNDETECTED_RECOMMENDATIONS"
)

var allowedIssueStateChangeByAutoResolveUndetectedRecommendationsReasonEnumValues = []IssueStateChangeByAutoResolveUndetectedRecommendationsReason{
	ISSUESTATECHANGEBYAUTORESOLVEUNDETECTEDRECOMMENDATIONSREASON_AUTO_RESOLVE_UNDETECTED_RECOMMENDATIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByAutoResolveUndetectedRecommendationsReason) GetAllowedValues() []IssueStateChangeByAutoResolveUndetectedRecommendationsReason {
	return allowedIssueStateChangeByAutoResolveUndetectedRecommendationsReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByAutoResolveUndetectedRecommendationsReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByAutoResolveUndetectedRecommendationsReason(value)
	return nil
}

// NewIssueStateChangeByAutoResolveUndetectedRecommendationsReasonFromValue returns a pointer to a valid IssueStateChangeByAutoResolveUndetectedRecommendationsReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByAutoResolveUndetectedRecommendationsReasonFromValue(v string) (*IssueStateChangeByAutoResolveUndetectedRecommendationsReason, error) {
	ev := IssueStateChangeByAutoResolveUndetectedRecommendationsReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByAutoResolveUndetectedRecommendationsReason: valid values are %v", v, allowedIssueStateChangeByAutoResolveUndetectedRecommendationsReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByAutoResolveUndetectedRecommendationsReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByAutoResolveUndetectedRecommendationsReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByAutoResolveUndetectedRecommendationsReason value.
func (v IssueStateChangeByAutoResolveUndetectedRecommendationsReason) Ptr() *IssueStateChangeByAutoResolveUndetectedRecommendationsReason {
	return &v
}
