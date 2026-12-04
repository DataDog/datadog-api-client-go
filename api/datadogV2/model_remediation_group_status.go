// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RemediationGroupStatus Where the group's remediation stands, from its case: `triage` when the group has no case, then `open`,
// `in_progress`, or `closed`, following the status of the case. The status follows the group's findings within
// an hour.
type RemediationGroupStatus string

// List of RemediationGroupStatus.
const (
	REMEDIATIONGROUPSTATUS_TRIAGE      RemediationGroupStatus = "triage"
	REMEDIATIONGROUPSTATUS_OPEN        RemediationGroupStatus = "open"
	REMEDIATIONGROUPSTATUS_IN_PROGRESS RemediationGroupStatus = "in_progress"
	REMEDIATIONGROUPSTATUS_CLOSED      RemediationGroupStatus = "closed"
)

var allowedRemediationGroupStatusEnumValues = []RemediationGroupStatus{
	REMEDIATIONGROUPSTATUS_TRIAGE,
	REMEDIATIONGROUPSTATUS_OPEN,
	REMEDIATIONGROUPSTATUS_IN_PROGRESS,
	REMEDIATIONGROUPSTATUS_CLOSED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RemediationGroupStatus) GetAllowedValues() []RemediationGroupStatus {
	return allowedRemediationGroupStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RemediationGroupStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RemediationGroupStatus(value)
	return nil
}

// NewRemediationGroupStatusFromValue returns a pointer to a valid RemediationGroupStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRemediationGroupStatusFromValue(v string) (*RemediationGroupStatus, error) {
	ev := RemediationGroupStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RemediationGroupStatus: valid values are %v", v, allowedRemediationGroupStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RemediationGroupStatus) IsValid() bool {
	for _, existing := range allowedRemediationGroupStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RemediationGroupStatus value.
func (v RemediationGroupStatus) Ptr() *RemediationGroupStatus {
	return &v
}
