// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueImpactedAccountsType Type of the object.
type IssueImpactedAccountsType string

// List of IssueImpactedAccountsType.
const (
	ISSUEIMPACTEDACCOUNTSTYPE_ERROR_TRACKING_ISSUE_IMPACTED_ACCOUNTS IssueImpactedAccountsType = "error_tracking_issue_impacted_accounts"
)

var allowedIssueImpactedAccountsTypeEnumValues = []IssueImpactedAccountsType{
	ISSUEIMPACTEDACCOUNTSTYPE_ERROR_TRACKING_ISSUE_IMPACTED_ACCOUNTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueImpactedAccountsType) GetAllowedValues() []IssueImpactedAccountsType {
	return allowedIssueImpactedAccountsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueImpactedAccountsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueImpactedAccountsType(value)
	return nil
}

// NewIssueImpactedAccountsTypeFromValue returns a pointer to a valid IssueImpactedAccountsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueImpactedAccountsTypeFromValue(v string) (*IssueImpactedAccountsType, error) {
	ev := IssueImpactedAccountsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueImpactedAccountsType: valid values are %v", v, allowedIssueImpactedAccountsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueImpactedAccountsType) IsValid() bool {
	for _, existing := range allowedIssueImpactedAccountsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueImpactedAccountsType value.
func (v IssueImpactedAccountsType) Ptr() *IssueImpactedAccountsType {
	return &v
}
