// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingSkipReasonType Type of the skip reason resource.
type ErrorTrackingSkipReasonType string

// List of ErrorTrackingSkipReasonType.
const (
	ERRORTRACKINGSKIPREASONTYPE_ERROR_TRACKING_SKIP_REASON ErrorTrackingSkipReasonType = "error_tracking_skip_reason"
)

var allowedErrorTrackingSkipReasonTypeEnumValues = []ErrorTrackingSkipReasonType{
	ERRORTRACKINGSKIPREASONTYPE_ERROR_TRACKING_SKIP_REASON,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ErrorTrackingSkipReasonType) GetAllowedValues() []ErrorTrackingSkipReasonType {
	return allowedErrorTrackingSkipReasonTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ErrorTrackingSkipReasonType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ErrorTrackingSkipReasonType(value)
	return nil
}

// NewErrorTrackingSkipReasonTypeFromValue returns a pointer to a valid ErrorTrackingSkipReasonType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewErrorTrackingSkipReasonTypeFromValue(v string) (*ErrorTrackingSkipReasonType, error) {
	ev := ErrorTrackingSkipReasonType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ErrorTrackingSkipReasonType: valid values are %v", v, allowedErrorTrackingSkipReasonTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ErrorTrackingSkipReasonType) IsValid() bool {
	for _, existing := range allowedErrorTrackingSkipReasonTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ErrorTrackingSkipReasonType value.
func (v ErrorTrackingSkipReasonType) Ptr() *ErrorTrackingSkipReasonType {
	return &v
}
