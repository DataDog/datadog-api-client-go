// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByPullRequestLinkReason Why the issue state changed.
type IssueStateChangeByPullRequestLinkReason string

// List of IssueStateChangeByPullRequestLinkReason.
const (
	ISSUESTATECHANGEBYPULLREQUESTLINKREASON_PULL_REQUEST_LINK IssueStateChangeByPullRequestLinkReason = "PULL_REQUEST_LINK"
)

var allowedIssueStateChangeByPullRequestLinkReasonEnumValues = []IssueStateChangeByPullRequestLinkReason{
	ISSUESTATECHANGEBYPULLREQUESTLINKREASON_PULL_REQUEST_LINK,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByPullRequestLinkReason) GetAllowedValues() []IssueStateChangeByPullRequestLinkReason {
	return allowedIssueStateChangeByPullRequestLinkReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByPullRequestLinkReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByPullRequestLinkReason(value)
	return nil
}

// NewIssueStateChangeByPullRequestLinkReasonFromValue returns a pointer to a valid IssueStateChangeByPullRequestLinkReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByPullRequestLinkReasonFromValue(v string) (*IssueStateChangeByPullRequestLinkReason, error) {
	ev := IssueStateChangeByPullRequestLinkReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByPullRequestLinkReason: valid values are %v", v, allowedIssueStateChangeByPullRequestLinkReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByPullRequestLinkReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByPullRequestLinkReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByPullRequestLinkReason value.
func (v IssueStateChangeByPullRequestLinkReason) Ptr() *IssueStateChangeByPullRequestLinkReason {
	return &v
}
