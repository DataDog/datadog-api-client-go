// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CohortWindowSize Alignment behavior by window type:
// - month is calendar aligned (months are not uniformly sized due to leap years, February, etc)
// - week is calendar aligned (starts on Monday), rather than using the same weekday as today
// - days are calculated relative to midnight
type CohortWindowSize string

// List of CohortWindowSize.
const (
	COHORTWINDOWSIZE_DAY   CohortWindowSize = "day"
	COHORTWINDOWSIZE_WEEK  CohortWindowSize = "week"
	COHORTWINDOWSIZE_MONTH CohortWindowSize = "month"
)

var allowedCohortWindowSizeEnumValues = []CohortWindowSize{
	COHORTWINDOWSIZE_DAY,
	COHORTWINDOWSIZE_WEEK,
	COHORTWINDOWSIZE_MONTH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CohortWindowSize) GetAllowedValues() []CohortWindowSize {
	return allowedCohortWindowSizeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CohortWindowSize) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CohortWindowSize(value)
	return nil
}

// NewCohortWindowSizeFromValue returns a pointer to a valid CohortWindowSize
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCohortWindowSizeFromValue(v string) (*CohortWindowSize, error) {
	ev := CohortWindowSize(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CohortWindowSize: valid values are %v", v, allowedCohortWindowSizeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CohortWindowSize) IsValid() bool {
	for _, existing := range allowedCohortWindowSizeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CohortWindowSize value.
func (v CohortWindowSize) Ptr() *CohortWindowSize {
	return &v
}
