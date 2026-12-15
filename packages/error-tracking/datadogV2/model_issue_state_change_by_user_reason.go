// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByUserReason Why the issue state changed.
type IssueStateChangeByUserReason string

// List of IssueStateChangeByUserReason.
const (
	ISSUESTATECHANGEBYUSERREASON_USER IssueStateChangeByUserReason = "USER"
)

var allowedIssueStateChangeByUserReasonEnumValues = []IssueStateChangeByUserReason{
	ISSUESTATECHANGEBYUSERREASON_USER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByUserReason) GetAllowedValues() []IssueStateChangeByUserReason {
	return allowedIssueStateChangeByUserReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByUserReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByUserReason(value)
	return nil
}

// NewIssueStateChangeByUserReasonFromValue returns a pointer to a valid IssueStateChangeByUserReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByUserReasonFromValue(v string) (*IssueStateChangeByUserReason, error) {
	ev := IssueStateChangeByUserReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByUserReason: valid values are %v", v, allowedIssueStateChangeByUserReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByUserReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByUserReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByUserReason value.
func (v IssueStateChangeByUserReason) Ptr() *IssueStateChangeByUserReason {
	return &v
}
