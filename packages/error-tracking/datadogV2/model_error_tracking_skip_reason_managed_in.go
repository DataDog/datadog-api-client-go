// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingSkipReasonManagedIn Error Tracking settings page where you manage the skip reason.
type ErrorTrackingSkipReasonManagedIn string

// List of ErrorTrackingSkipReasonManagedIn.
const (
	ERRORTRACKINGSKIPREASONMANAGEDIN_RULES       ErrorTrackingSkipReasonManagedIn = "rules"
	ERRORTRACKINGSKIPREASONMANAGEDIN_RATE_LIMITS ErrorTrackingSkipReasonManagedIn = "rate_limits"
)

var allowedErrorTrackingSkipReasonManagedInEnumValues = []ErrorTrackingSkipReasonManagedIn{
	ERRORTRACKINGSKIPREASONMANAGEDIN_RULES,
	ERRORTRACKINGSKIPREASONMANAGEDIN_RATE_LIMITS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ErrorTrackingSkipReasonManagedIn) GetAllowedValues() []ErrorTrackingSkipReasonManagedIn {
	return allowedErrorTrackingSkipReasonManagedInEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ErrorTrackingSkipReasonManagedIn) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ErrorTrackingSkipReasonManagedIn(value)
	return nil
}

// NewErrorTrackingSkipReasonManagedInFromValue returns a pointer to a valid ErrorTrackingSkipReasonManagedIn
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewErrorTrackingSkipReasonManagedInFromValue(v string) (*ErrorTrackingSkipReasonManagedIn, error) {
	ev := ErrorTrackingSkipReasonManagedIn(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ErrorTrackingSkipReasonManagedIn: valid values are %v", v, allowedErrorTrackingSkipReasonManagedInEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ErrorTrackingSkipReasonManagedIn) IsValid() bool {
	for _, existing := range allowedErrorTrackingSkipReasonManagedInEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ErrorTrackingSkipReasonManagedIn value.
func (v ErrorTrackingSkipReasonManagedIn) Ptr() *ErrorTrackingSkipReasonManagedIn {
	return &v
}
