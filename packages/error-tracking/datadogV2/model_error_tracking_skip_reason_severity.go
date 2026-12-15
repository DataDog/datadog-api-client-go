// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingSkipReasonSeverity Whether the skip reason indicates a problem to fix or expected behavior.
type ErrorTrackingSkipReasonSeverity string

// List of ErrorTrackingSkipReasonSeverity.
const (
	ERRORTRACKINGSKIPREASONSEVERITY_NEEDS_ATTENTION ErrorTrackingSkipReasonSeverity = "needs_attention"
	ERRORTRACKINGSKIPREASONSEVERITY_BY_DESIGN       ErrorTrackingSkipReasonSeverity = "by_design"
)

var allowedErrorTrackingSkipReasonSeverityEnumValues = []ErrorTrackingSkipReasonSeverity{
	ERRORTRACKINGSKIPREASONSEVERITY_NEEDS_ATTENTION,
	ERRORTRACKINGSKIPREASONSEVERITY_BY_DESIGN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ErrorTrackingSkipReasonSeverity) GetAllowedValues() []ErrorTrackingSkipReasonSeverity {
	return allowedErrorTrackingSkipReasonSeverityEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ErrorTrackingSkipReasonSeverity) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ErrorTrackingSkipReasonSeverity(value)
	return nil
}

// NewErrorTrackingSkipReasonSeverityFromValue returns a pointer to a valid ErrorTrackingSkipReasonSeverity
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewErrorTrackingSkipReasonSeverityFromValue(v string) (*ErrorTrackingSkipReasonSeverity, error) {
	ev := ErrorTrackingSkipReasonSeverity(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ErrorTrackingSkipReasonSeverity: valid values are %v", v, allowedErrorTrackingSkipReasonSeverityEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ErrorTrackingSkipReasonSeverity) IsValid() bool {
	for _, existing := range allowedErrorTrackingSkipReasonSeverityEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ErrorTrackingSkipReasonSeverity value.
func (v ErrorTrackingSkipReasonSeverity) Ptr() *ErrorTrackingSkipReasonSeverity {
	return &v
}
