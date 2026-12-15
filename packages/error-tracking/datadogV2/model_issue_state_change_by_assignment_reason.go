// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByAssignmentReason Why the issue state changed.
type IssueStateChangeByAssignmentReason string

// List of IssueStateChangeByAssignmentReason.
const (
	ISSUESTATECHANGEBYASSIGNMENTREASON_ASSIGNMENT IssueStateChangeByAssignmentReason = "ASSIGNMENT"
)

var allowedIssueStateChangeByAssignmentReasonEnumValues = []IssueStateChangeByAssignmentReason{
	ISSUESTATECHANGEBYASSIGNMENTREASON_ASSIGNMENT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByAssignmentReason) GetAllowedValues() []IssueStateChangeByAssignmentReason {
	return allowedIssueStateChangeByAssignmentReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByAssignmentReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByAssignmentReason(value)
	return nil
}

// NewIssueStateChangeByAssignmentReasonFromValue returns a pointer to a valid IssueStateChangeByAssignmentReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByAssignmentReasonFromValue(v string) (*IssueStateChangeByAssignmentReason, error) {
	ev := IssueStateChangeByAssignmentReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByAssignmentReason: valid values are %v", v, allowedIssueStateChangeByAssignmentReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByAssignmentReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByAssignmentReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByAssignmentReason value.
func (v IssueStateChangeByAssignmentReason) Ptr() *IssueStateChangeByAssignmentReason {
	return &v
}
