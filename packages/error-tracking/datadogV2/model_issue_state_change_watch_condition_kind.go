// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeWatchConditionKind Kind of the watch condition that was met.
type IssueStateChangeWatchConditionKind string

// List of IssueStateChangeWatchConditionKind.
const (
	ISSUESTATECHANGEWATCHCONDITIONKIND_OCCURRENCES  IssueStateChangeWatchConditionKind = "OCCURRENCES"
	ISSUESTATECHANGEWATCHCONDITIONKIND_CARDINALITY  IssueStateChangeWatchConditionKind = "CARDINALITY"
	ISSUESTATECHANGEWATCHCONDITIONKIND_ELAPSED_TIME IssueStateChangeWatchConditionKind = "ELAPSED_TIME"
)

var allowedIssueStateChangeWatchConditionKindEnumValues = []IssueStateChangeWatchConditionKind{
	ISSUESTATECHANGEWATCHCONDITIONKIND_OCCURRENCES,
	ISSUESTATECHANGEWATCHCONDITIONKIND_CARDINALITY,
	ISSUESTATECHANGEWATCHCONDITIONKIND_ELAPSED_TIME,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeWatchConditionKind) GetAllowedValues() []IssueStateChangeWatchConditionKind {
	return allowedIssueStateChangeWatchConditionKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeWatchConditionKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeWatchConditionKind(value)
	return nil
}

// NewIssueStateChangeWatchConditionKindFromValue returns a pointer to a valid IssueStateChangeWatchConditionKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeWatchConditionKindFromValue(v string) (*IssueStateChangeWatchConditionKind, error) {
	ev := IssueStateChangeWatchConditionKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeWatchConditionKind: valid values are %v", v, allowedIssueStateChangeWatchConditionKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeWatchConditionKind) IsValid() bool {
	for _, existing := range allowedIssueStateChangeWatchConditionKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeWatchConditionKind value.
func (v IssueStateChangeWatchConditionKind) Ptr() *IssueStateChangeWatchConditionKind {
	return &v
}
