// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByRegressionNaiveReason Why the issue state changed.
type IssueStateChangeByRegressionNaiveReason string

// List of IssueStateChangeByRegressionNaiveReason.
const (
	ISSUESTATECHANGEBYREGRESSIONNAIVEREASON_REGRESSION_NAIVE IssueStateChangeByRegressionNaiveReason = "REGRESSION_NAIVE"
)

var allowedIssueStateChangeByRegressionNaiveReasonEnumValues = []IssueStateChangeByRegressionNaiveReason{
	ISSUESTATECHANGEBYREGRESSIONNAIVEREASON_REGRESSION_NAIVE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStateChangeByRegressionNaiveReason) GetAllowedValues() []IssueStateChangeByRegressionNaiveReason {
	return allowedIssueStateChangeByRegressionNaiveReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStateChangeByRegressionNaiveReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStateChangeByRegressionNaiveReason(value)
	return nil
}

// NewIssueStateChangeByRegressionNaiveReasonFromValue returns a pointer to a valid IssueStateChangeByRegressionNaiveReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStateChangeByRegressionNaiveReasonFromValue(v string) (*IssueStateChangeByRegressionNaiveReason, error) {
	ev := IssueStateChangeByRegressionNaiveReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStateChangeByRegressionNaiveReason: valid values are %v", v, allowedIssueStateChangeByRegressionNaiveReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStateChangeByRegressionNaiveReason) IsValid() bool {
	for _, existing := range allowedIssueStateChangeByRegressionNaiveReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStateChangeByRegressionNaiveReason value.
func (v IssueStateChangeByRegressionNaiveReason) Ptr() *IssueStateChangeByRegressionNaiveReason {
	return &v
}
