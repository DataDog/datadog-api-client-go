// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueLifecycleEventType Type of the life cycle event.
type IssueLifecycleEventType string

// List of IssueLifecycleEventType.
const (
	ISSUELIFECYCLEEVENTTYPE_ERROR_TRACKING_ISSUE_STATE_CHANGE IssueLifecycleEventType = "error_tracking_issue_state_change"
)

var allowedIssueLifecycleEventTypeEnumValues = []IssueLifecycleEventType{
	ISSUELIFECYCLEEVENTTYPE_ERROR_TRACKING_ISSUE_STATE_CHANGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueLifecycleEventType) GetAllowedValues() []IssueLifecycleEventType {
	return allowedIssueLifecycleEventTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueLifecycleEventType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueLifecycleEventType(value)
	return nil
}

// NewIssueLifecycleEventTypeFromValue returns a pointer to a valid IssueLifecycleEventType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueLifecycleEventTypeFromValue(v string) (*IssueLifecycleEventType, error) {
	ev := IssueLifecycleEventType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueLifecycleEventType: valid values are %v", v, allowedIssueLifecycleEventTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueLifecycleEventType) IsValid() bool {
	for _, existing := range allowedIssueLifecycleEventTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueLifecycleEventType value.
func (v IssueLifecycleEventType) Ptr() *IssueLifecycleEventType {
	return &v
}
