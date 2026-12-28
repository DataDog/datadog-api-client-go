// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// JiraAccountStatus Status of the OAuth 2.0 connection for a Jira account. Only present for accounts connected with OAuth 2.0.
type JiraAccountStatus string

// List of JiraAccountStatus.
const (
	JIRAACCOUNTSTATUS_ACTIVE      JiraAccountStatus = "active"
	JIRAACCOUNTSTATUS_ERROR       JiraAccountStatus = "error"
	JIRAACCOUNTSTATUS_PENDING     JiraAccountStatus = "pending"
	JIRAACCOUNTSTATUS_UNSPECIFIED JiraAccountStatus = "unspecified"
)

var allowedJiraAccountStatusEnumValues = []JiraAccountStatus{
	JIRAACCOUNTSTATUS_ACTIVE,
	JIRAACCOUNTSTATUS_ERROR,
	JIRAACCOUNTSTATUS_PENDING,
	JIRAACCOUNTSTATUS_UNSPECIFIED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *JiraAccountStatus) GetAllowedValues() []JiraAccountStatus {
	return allowedJiraAccountStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *JiraAccountStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = JiraAccountStatus(value)
	return nil
}

// NewJiraAccountStatusFromValue returns a pointer to a valid JiraAccountStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewJiraAccountStatusFromValue(v string) (*JiraAccountStatus, error) {
	ev := JiraAccountStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for JiraAccountStatus: valid values are %v", v, allowedJiraAccountStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v JiraAccountStatus) IsValid() bool {
	for _, existing := range allowedJiraAccountStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to JiraAccountStatus value.
func (v JiraAccountStatus) Ptr() *JiraAccountStatus {
	return &v
}
