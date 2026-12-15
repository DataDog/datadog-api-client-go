// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangePullRequestEvent What happened to the pull request.
type IssueStateChangePullRequestEvent string

// List of IssueStateChangePullRequestEvent.
const (
	ISSUESTATECHANGEPULLREQUESTEVENT_LINKED   IssueStateChangePullRequestEvent = "linked"
	ISSUESTATECHANGEPULLREQUESTEVENT_UNLINKED IssueStateChangePullRequestEvent = "unlinked"
	ISSUESTATECHANGEPULLREQUESTEVENT_MERGED   IssueStateChangePullRequestEvent = "merged"
	ISSUESTATECHANGEPULLREQUESTEVENT_CLOSED   IssueStateChangePullRequestEvent = "closed"
	ISSUESTATECHANGEPULLREQUESTEVENT_REOPENED IssueStateChangePullRequestEvent = "reopened"
)

var allowedIssueStateChangePullRequestEventEnumValues = []IssueStateChangePullRequestEvent{
	ISSUESTATECHANGEPULLREQUESTEVENT_LINKED,
	ISSUESTATECHANGEPULLREQUESTEVENT_UNLINKED,
	ISSUESTATECHANGEPULLREQUESTEVENT_MERGED,
	ISSUESTATECHANGEPULLREQUESTEVENT_CLOSED,
	ISSUESTATECHANGEPULLREQUESTEVENT_REOPENED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangePullRequestEvent) GetAllowedValues() []IssueStateChangePullRequestEvent {
	return allowedIssueStateChangePullRequestEventEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangePullRequestEvent) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangePullRequestEvent(value)
	return nil
}

// NewIssueStateChangePullRequestEventFromValue returns a pointer to a valid IssueStateChangePullRequestEvent
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangePullRequestEventFromValue(v string) (*IssueStateChangePullRequestEvent, error) {
	ev := IssueStateChangePullRequestEvent(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangePullRequestEvent: valid values are %v", v, allowedIssueStateChangePullRequestEventEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangePullRequestEvent) IsValid() bool {
	for _, existing := range allowedIssueStateChangePullRequestEventEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangePullRequestEvent value.
func (v IssueStateChangePullRequestEvent) Ptr() *IssueStateChangePullRequestEvent {
	return &v
}
