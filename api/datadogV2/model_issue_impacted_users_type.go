// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueImpactedUsersType Type of the object.
type IssueImpactedUsersType string

// List of IssueImpactedUsersType.
const (
	ISSUEIMPACTEDUSERSTYPE_ERROR_TRACKING_ISSUE_IMPACTED_USERS IssueImpactedUsersType = "error_tracking_issue_impacted_users"
)

var allowedIssueImpactedUsersTypeEnumValues = []IssueImpactedUsersType{
	ISSUEIMPACTEDUSERSTYPE_ERROR_TRACKING_ISSUE_IMPACTED_USERS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueImpactedUsersType) GetAllowedValues() []IssueImpactedUsersType {
	return allowedIssueImpactedUsersTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueImpactedUsersType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueImpactedUsersType(value)
	return nil
}

// NewIssueImpactedUsersTypeFromValue returns a pointer to a valid IssueImpactedUsersType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueImpactedUsersTypeFromValue(v string) (*IssueImpactedUsersType, error) {
	ev := IssueImpactedUsersType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueImpactedUsersType: valid values are %v", v, allowedIssueImpactedUsersTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueImpactedUsersType) IsValid() bool {
	for _, existing := range allowedIssueImpactedUsersTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueImpactedUsersType value.
func (v IssueImpactedUsersType) Ptr() *IssueImpactedUsersType {
	return &v
}
