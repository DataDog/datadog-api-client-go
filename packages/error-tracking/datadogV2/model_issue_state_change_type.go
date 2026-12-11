// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeType Type of the object.
type IssueStateChangeType string

// List of IssueStateChangeType.
const (
	ISSUESTATECHANGETYPE_ERROR_TRACKING_ISSUE_STATE_CHANGE IssueStateChangeType = "error_tracking_issue_state_change"
)

var allowedIssueStateChangeTypeEnumValues = []IssueStateChangeType{
	ISSUESTATECHANGETYPE_ERROR_TRACKING_ISSUE_STATE_CHANGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeType) GetAllowedValues() []IssueStateChangeType {
	return allowedIssueStateChangeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeType(value)
	return nil
}

// NewIssueStateChangeTypeFromValue returns a pointer to a valid IssueStateChangeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeTypeFromValue(v string) (*IssueStateChangeType, error) {
	ev := IssueStateChangeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeType: valid values are %v", v, allowedIssueStateChangeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeType) IsValid() bool {
	for _, existing := range allowedIssueStateChangeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeType value.
func (v IssueStateChangeType) Ptr() *IssueStateChangeType {
	return &v
}
