// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByUnknownReason Why the issue state changed.
type IssueStateChangeByUnknownReason string

// List of IssueStateChangeByUnknownReason.
const (
	ISSUESTATECHANGEBYUNKNOWNREASON_UNKNOWN IssueStateChangeByUnknownReason = "UNKNOWN"
)

var allowedIssueStateChangeByUnknownReasonEnumValues = []IssueStateChangeByUnknownReason{
	ISSUESTATECHANGEBYUNKNOWNREASON_UNKNOWN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByUnknownReason) GetAllowedValues() []IssueStateChangeByUnknownReason {
	return allowedIssueStateChangeByUnknownReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByUnknownReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByUnknownReason(value)
	return nil
}

// NewIssueStateChangeByUnknownReasonFromValue returns a pointer to a valid IssueStateChangeByUnknownReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByUnknownReasonFromValue(v string) (*IssueStateChangeByUnknownReason, error) {
	ev := IssueStateChangeByUnknownReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByUnknownReason: valid values are %v", v, allowedIssueStateChangeByUnknownReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByUnknownReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByUnknownReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByUnknownReason value.
func (v IssueStateChangeByUnknownReason) Ptr() *IssueStateChangeByUnknownReason {
	return &v
}
