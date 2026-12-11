// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByRegressionVersionAwareReason Why the issue state changed.
type IssueStateChangeByRegressionVersionAwareReason string

// List of IssueStateChangeByRegressionVersionAwareReason.
const (
	ISSUESTATECHANGEBYREGRESSIONVERSIONAWAREREASON_REGRESSION_VERSION_AWARE IssueStateChangeByRegressionVersionAwareReason = "REGRESSION_VERSION_AWARE"
)

var allowedIssueStateChangeByRegressionVersionAwareReasonEnumValues = []IssueStateChangeByRegressionVersionAwareReason{
	ISSUESTATECHANGEBYREGRESSIONVERSIONAWAREREASON_REGRESSION_VERSION_AWARE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByRegressionVersionAwareReason) GetAllowedValues() []IssueStateChangeByRegressionVersionAwareReason {
	return allowedIssueStateChangeByRegressionVersionAwareReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByRegressionVersionAwareReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByRegressionVersionAwareReason(value)
	return nil
}

// NewIssueStateChangeByRegressionVersionAwareReasonFromValue returns a pointer to a valid IssueStateChangeByRegressionVersionAwareReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByRegressionVersionAwareReasonFromValue(v string) (*IssueStateChangeByRegressionVersionAwareReason, error) {
	ev := IssueStateChangeByRegressionVersionAwareReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByRegressionVersionAwareReason: valid values are %v", v, allowedIssueStateChangeByRegressionVersionAwareReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByRegressionVersionAwareReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByRegressionVersionAwareReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByRegressionVersionAwareReason value.
func (v IssueStateChangeByRegressionVersionAwareReason) Ptr() *IssueStateChangeByRegressionVersionAwareReason {
	return &v
}
