// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByPublicApiReason Why the issue state changed.
type IssueStateChangeByPublicApiReason string

// List of IssueStateChangeByPublicApiReason.
const (
	ISSUESTATECHANGEBYPUBLICAPIREASON_PUBLIC_API IssueStateChangeByPublicApiReason = "PUBLIC_API"
)

var allowedIssueStateChangeByPublicApiReasonEnumValues = []IssueStateChangeByPublicApiReason{
	ISSUESTATECHANGEBYPUBLICAPIREASON_PUBLIC_API,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByPublicApiReason) GetAllowedValues() []IssueStateChangeByPublicApiReason {
	return allowedIssueStateChangeByPublicApiReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByPublicApiReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByPublicApiReason(value)
	return nil
}

// NewIssueStateChangeByPublicApiReasonFromValue returns a pointer to a valid IssueStateChangeByPublicApiReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByPublicApiReasonFromValue(v string) (*IssueStateChangeByPublicApiReason, error) {
	ev := IssueStateChangeByPublicApiReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByPublicApiReason: valid values are %v", v, allowedIssueStateChangeByPublicApiReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByPublicApiReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByPublicApiReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByPublicApiReason value.
func (v IssueStateChangeByPublicApiReason) Ptr() *IssueStateChangeByPublicApiReason {
	return &v
}
