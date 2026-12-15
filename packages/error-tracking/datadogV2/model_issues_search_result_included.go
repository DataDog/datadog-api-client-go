// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssuesSearchResultIncluded - An array of related resources, returned when the `include` query parameter is used.
type IssuesSearchResultIncluded struct {
	Issue            *Issue
	IssueCase        *IssueCase
	IssueUser        *IssueUser
	IssueTeam        *IssueTeam
	IssuePullRequest *IssuePullRequest
	IssueWatch       *IssueWatch

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// IssueAsIssuesSearchResultIncluded is a convenience function that returns Issue wrapped in IssuesSearchResultIncluded.
func IssueAsIssuesSearchResultIncluded(v *Issue) IssuesSearchResultIncluded {
	return IssuesSearchResultIncluded{Issue: v}
}

// IssueCaseAsIssuesSearchResultIncluded is a convenience function that returns IssueCase wrapped in IssuesSearchResultIncluded.
func IssueCaseAsIssuesSearchResultIncluded(v *IssueCase) IssuesSearchResultIncluded {
	return IssuesSearchResultIncluded{IssueCase: v}
}

// IssueUserAsIssuesSearchResultIncluded is a convenience function that returns IssueUser wrapped in IssuesSearchResultIncluded.
func IssueUserAsIssuesSearchResultIncluded(v *IssueUser) IssuesSearchResultIncluded {
	return IssuesSearchResultIncluded{IssueUser: v}
}

// IssueTeamAsIssuesSearchResultIncluded is a convenience function that returns IssueTeam wrapped in IssuesSearchResultIncluded.
func IssueTeamAsIssuesSearchResultIncluded(v *IssueTeam) IssuesSearchResultIncluded {
	return IssuesSearchResultIncluded{IssueTeam: v}
}

// IssuePullRequestAsIssuesSearchResultIncluded is a convenience function that returns IssuePullRequest wrapped in IssuesSearchResultIncluded.
func IssuePullRequestAsIssuesSearchResultIncluded(v *IssuePullRequest) IssuesSearchResultIncluded {
	return IssuesSearchResultIncluded{IssuePullRequest: v}
}

// IssueWatchAsIssuesSearchResultIncluded is a convenience function that returns IssueWatch wrapped in IssuesSearchResultIncluded.
func IssueWatchAsIssuesSearchResultIncluded(v *IssueWatch) IssuesSearchResultIncluded {
	return IssuesSearchResultIncluded{IssueWatch: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *IssuesSearchResultIncluded) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into Issue
	err = datadog.Unmarshal(data, &obj.Issue)
	if err == nil {
		if obj.Issue != nil && obj.Issue.UnparsedObject == nil {
			jsonIssue, _ := datadog.Marshal(obj.Issue)
			if string(jsonIssue) == "{}" { // empty struct
				obj.Issue = nil
			} else {
				match++
			}
		} else {
			obj.Issue = nil
		}
	} else {
		obj.Issue = nil
	}

	// try to unmarshal data into IssueCase
	err = datadog.Unmarshal(data, &obj.IssueCase)
	if err == nil {
		if obj.IssueCase != nil && obj.IssueCase.UnparsedObject == nil {
			jsonIssueCase, _ := datadog.Marshal(obj.IssueCase)
			if string(jsonIssueCase) == "{}" { // empty struct
				obj.IssueCase = nil
			} else {
				match++
			}
		} else {
			obj.IssueCase = nil
		}
	} else {
		obj.IssueCase = nil
	}

	// try to unmarshal data into IssueUser
	err = datadog.Unmarshal(data, &obj.IssueUser)
	if err == nil {
		if obj.IssueUser != nil && obj.IssueUser.UnparsedObject == nil {
			jsonIssueUser, _ := datadog.Marshal(obj.IssueUser)
			if string(jsonIssueUser) == "{}" { // empty struct
				obj.IssueUser = nil
			} else {
				match++
			}
		} else {
			obj.IssueUser = nil
		}
	} else {
		obj.IssueUser = nil
	}

	// try to unmarshal data into IssueTeam
	err = datadog.Unmarshal(data, &obj.IssueTeam)
	if err == nil {
		if obj.IssueTeam != nil && obj.IssueTeam.UnparsedObject == nil {
			jsonIssueTeam, _ := datadog.Marshal(obj.IssueTeam)
			if string(jsonIssueTeam) == "{}" { // empty struct
				obj.IssueTeam = nil
			} else {
				match++
			}
		} else {
			obj.IssueTeam = nil
		}
	} else {
		obj.IssueTeam = nil
	}

	// try to unmarshal data into IssuePullRequest
	err = datadog.Unmarshal(data, &obj.IssuePullRequest)
	if err == nil {
		if obj.IssuePullRequest != nil && obj.IssuePullRequest.UnparsedObject == nil {
			jsonIssuePullRequest, _ := datadog.Marshal(obj.IssuePullRequest)
			if string(jsonIssuePullRequest) == "{}" { // empty struct
				obj.IssuePullRequest = nil
			} else {
				match++
			}
		} else {
			obj.IssuePullRequest = nil
		}
	} else {
		obj.IssuePullRequest = nil
	}

	// try to unmarshal data into IssueWatch
	err = datadog.Unmarshal(data, &obj.IssueWatch)
	if err == nil {
		if obj.IssueWatch != nil && obj.IssueWatch.UnparsedObject == nil {
			jsonIssueWatch, _ := datadog.Marshal(obj.IssueWatch)
			if string(jsonIssueWatch) == "{}" { // empty struct
				obj.IssueWatch = nil
			} else {
				match++
			}
		} else {
			obj.IssueWatch = nil
		}
	} else {
		obj.IssueWatch = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.Issue = nil
		obj.IssueCase = nil
		obj.IssueUser = nil
		obj.IssueTeam = nil
		obj.IssuePullRequest = nil
		obj.IssueWatch = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj IssuesSearchResultIncluded) MarshalJSON() ([]byte, error) {
	if obj.Issue != nil {
		return datadog.Marshal(&obj.Issue)
	}

	if obj.IssueCase != nil {
		return datadog.Marshal(&obj.IssueCase)
	}

	if obj.IssueUser != nil {
		return datadog.Marshal(&obj.IssueUser)
	}

	if obj.IssueTeam != nil {
		return datadog.Marshal(&obj.IssueTeam)
	}

	if obj.IssuePullRequest != nil {
		return datadog.Marshal(&obj.IssuePullRequest)
	}

	if obj.IssueWatch != nil {
		return datadog.Marshal(&obj.IssueWatch)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *IssuesSearchResultIncluded) GetActualInstance() interface{} {
	if obj.Issue != nil {
		return obj.Issue
	}

	if obj.IssueCase != nil {
		return obj.IssueCase
	}

	if obj.IssueUser != nil {
		return obj.IssueUser
	}

	if obj.IssueTeam != nil {
		return obj.IssueTeam
	}

	if obj.IssuePullRequest != nil {
		return obj.IssuePullRequest
	}

	if obj.IssueWatch != nil {
		return obj.IssueWatch
	}

	// all schemas are nil
	return nil
}
