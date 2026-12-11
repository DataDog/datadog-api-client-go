// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByIssueWatchReason Why the issue state changed.
type IssueStateChangeByIssueWatchReason string

// List of IssueStateChangeByIssueWatchReason.
const (
	ISSUESTATECHANGEBYISSUEWATCHREASON_ISSUE_WATCH IssueStateChangeByIssueWatchReason = "ISSUE_WATCH"
)

var allowedIssueStateChangeByIssueWatchReasonEnumValues = []IssueStateChangeByIssueWatchReason{
	ISSUESTATECHANGEBYISSUEWATCHREASON_ISSUE_WATCH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByIssueWatchReason) GetAllowedValues() []IssueStateChangeByIssueWatchReason {
	return allowedIssueStateChangeByIssueWatchReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByIssueWatchReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByIssueWatchReason(value)
	return nil
}

// NewIssueStateChangeByIssueWatchReasonFromValue returns a pointer to a valid IssueStateChangeByIssueWatchReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByIssueWatchReasonFromValue(v string) (*IssueStateChangeByIssueWatchReason, error) {
	ev := IssueStateChangeByIssueWatchReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByIssueWatchReason: valid values are %v", v, allowedIssueStateChangeByIssueWatchReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByIssueWatchReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByIssueWatchReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByIssueWatchReason value.
func (v IssueStateChangeByIssueWatchReason) Ptr() *IssueStateChangeByIssueWatchReason {
	return &v
}
