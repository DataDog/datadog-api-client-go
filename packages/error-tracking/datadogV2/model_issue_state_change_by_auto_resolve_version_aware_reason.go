// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByAutoResolveVersionAwareReason Why the issue state changed.
type IssueStateChangeByAutoResolveVersionAwareReason string

// List of IssueStateChangeByAutoResolveVersionAwareReason.
const (
	ISSUESTATECHANGEBYAUTORESOLVEVERSIONAWAREREASON_AUTO_RESOLVE_VERSION_AWARE IssueStateChangeByAutoResolveVersionAwareReason = "AUTO_RESOLVE_VERSION_AWARE"
)

var allowedIssueStateChangeByAutoResolveVersionAwareReasonEnumValues = []IssueStateChangeByAutoResolveVersionAwareReason{
	ISSUESTATECHANGEBYAUTORESOLVEVERSIONAWAREREASON_AUTO_RESOLVE_VERSION_AWARE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByAutoResolveVersionAwareReason) GetAllowedValues() []IssueStateChangeByAutoResolveVersionAwareReason {
	return allowedIssueStateChangeByAutoResolveVersionAwareReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByAutoResolveVersionAwareReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByAutoResolveVersionAwareReason(value)
	return nil
}

// NewIssueStateChangeByAutoResolveVersionAwareReasonFromValue returns a pointer to a valid IssueStateChangeByAutoResolveVersionAwareReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByAutoResolveVersionAwareReasonFromValue(v string) (*IssueStateChangeByAutoResolveVersionAwareReason, error) {
	ev := IssueStateChangeByAutoResolveVersionAwareReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByAutoResolveVersionAwareReason: valid values are %v", v, allowedIssueStateChangeByAutoResolveVersionAwareReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByAutoResolveVersionAwareReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByAutoResolveVersionAwareReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByAutoResolveVersionAwareReason value.
func (v IssueStateChangeByAutoResolveVersionAwareReason) Ptr() *IssueStateChangeByAutoResolveVersionAwareReason {
	return &v
}
