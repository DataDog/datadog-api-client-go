// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingIngestionSummaryType Type of the ingestion summary resource.
type ErrorTrackingIngestionSummaryType string

// List of ErrorTrackingIngestionSummaryType.
const (
	ERRORTRACKINGINGESTIONSUMMARYTYPE_ERROR_TRACKING_INGESTION_SUMMARY ErrorTrackingIngestionSummaryType = "error_tracking_ingestion_summary"
)

var allowedErrorTrackingIngestionSummaryTypeEnumValues = []ErrorTrackingIngestionSummaryType{
	ERRORTRACKINGINGESTIONSUMMARYTYPE_ERROR_TRACKING_INGESTION_SUMMARY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ErrorTrackingIngestionSummaryType) GetAllowedValues() []ErrorTrackingIngestionSummaryType {
	return allowedErrorTrackingIngestionSummaryTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ErrorTrackingIngestionSummaryType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ErrorTrackingIngestionSummaryType(value)
	return nil
}

// NewErrorTrackingIngestionSummaryTypeFromValue returns a pointer to a valid ErrorTrackingIngestionSummaryType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewErrorTrackingIngestionSummaryTypeFromValue(v string) (*ErrorTrackingIngestionSummaryType, error) {
	ev := ErrorTrackingIngestionSummaryType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ErrorTrackingIngestionSummaryType: valid values are %v", v, allowedErrorTrackingIngestionSummaryTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ErrorTrackingIngestionSummaryType) IsValid() bool {
	for _, existing := range allowedErrorTrackingIngestionSummaryTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ErrorTrackingIngestionSummaryType value.
func (v ErrorTrackingIngestionSummaryType) Ptr() *ErrorTrackingIngestionSummaryType {
	return &v
}
