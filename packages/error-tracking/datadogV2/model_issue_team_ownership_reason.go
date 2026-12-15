// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueTeamOwnershipReason Why the team owns the issue: `manual` when a user added it, `codeowners` from the repository's CODEOWNERS file,
// or `attribute` from the `team` attribute of the issue's errors.
type IssueTeamOwnershipReason string

// List of IssueTeamOwnershipReason.
const (
	ISSUETEAMOWNERSHIPREASON_MANUAL     IssueTeamOwnershipReason = "manual"
	ISSUETEAMOWNERSHIPREASON_CODEOWNERS IssueTeamOwnershipReason = "codeowners"
	ISSUETEAMOWNERSHIPREASON_ATTRIBUTE  IssueTeamOwnershipReason = "attribute"
)

var allowedIssueTeamOwnershipReasonEnumValues = []IssueTeamOwnershipReason{
	ISSUETEAMOWNERSHIPREASON_MANUAL,
	ISSUETEAMOWNERSHIPREASON_CODEOWNERS,
	ISSUETEAMOWNERSHIPREASON_ATTRIBUTE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueTeamOwnershipReason) GetAllowedValues() []IssueTeamOwnershipReason {
	return allowedIssueTeamOwnershipReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueTeamOwnershipReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueTeamOwnershipReason(value)
	return nil
}

// NewIssueTeamOwnershipReasonFromValue returns a pointer to a valid IssueTeamOwnershipReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueTeamOwnershipReasonFromValue(v string) (*IssueTeamOwnershipReason, error) {
	ev := IssueTeamOwnershipReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueTeamOwnershipReason: valid values are %v", v, allowedIssueTeamOwnershipReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueTeamOwnershipReason) IsValid() bool {
	for _, existing := range allowedIssueTeamOwnershipReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueTeamOwnershipReason value.
func (v IssueTeamOwnershipReason) Ptr() *IssueTeamOwnershipReason {
	return &v
}
