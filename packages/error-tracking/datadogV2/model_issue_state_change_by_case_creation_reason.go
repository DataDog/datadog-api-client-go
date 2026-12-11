// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByCaseCreationReason Why the issue state changed.
type IssueStateChangeByCaseCreationReason string

// List of IssueStateChangeByCaseCreationReason.
const (
	ISSUESTATECHANGEBYCASECREATIONREASON_CASE_CREATION IssueStateChangeByCaseCreationReason = "CASE_CREATION"
)

var allowedIssueStateChangeByCaseCreationReasonEnumValues = []IssueStateChangeByCaseCreationReason{
	ISSUESTATECHANGEBYCASECREATIONREASON_CASE_CREATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByCaseCreationReason) GetAllowedValues() []IssueStateChangeByCaseCreationReason {
	return allowedIssueStateChangeByCaseCreationReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByCaseCreationReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByCaseCreationReason(value)
	return nil
}

// NewIssueStateChangeByCaseCreationReasonFromValue returns a pointer to a valid IssueStateChangeByCaseCreationReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByCaseCreationReasonFromValue(v string) (*IssueStateChangeByCaseCreationReason, error) {
	ev := IssueStateChangeByCaseCreationReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByCaseCreationReason: valid values are %v", v, allowedIssueStateChangeByCaseCreationReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByCaseCreationReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByCaseCreationReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByCaseCreationReason value.
func (v IssueStateChangeByCaseCreationReason) Ptr() *IssueStateChangeByCaseCreationReason {
	return &v
}
