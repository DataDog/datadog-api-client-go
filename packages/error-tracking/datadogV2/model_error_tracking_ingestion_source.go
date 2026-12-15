// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingIngestionSource Error Tracking ingestion source.
type ErrorTrackingIngestionSource string

// List of ErrorTrackingIngestionSource.
const (
	ERRORTRACKINGINGESTIONSOURCE_APM    ErrorTrackingIngestionSource = "apm"
	ERRORTRACKINGINGESTIONSOURCE_LOGS   ErrorTrackingIngestionSource = "logs"
	ERRORTRACKINGINGESTIONSOURCE_RUM    ErrorTrackingIngestionSource = "rum"
	ERRORTRACKINGINGESTIONSOURCE_LLMOBS ErrorTrackingIngestionSource = "llmobs"
)

var allowedErrorTrackingIngestionSourceEnumValues = []ErrorTrackingIngestionSource{
	ERRORTRACKINGINGESTIONSOURCE_APM,
	ERRORTRACKINGINGESTIONSOURCE_LOGS,
	ERRORTRACKINGINGESTIONSOURCE_RUM,
	ERRORTRACKINGINGESTIONSOURCE_LLMOBS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ErrorTrackingIngestionSource) GetAllowedValues() []ErrorTrackingIngestionSource {
	return allowedErrorTrackingIngestionSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ErrorTrackingIngestionSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ErrorTrackingIngestionSource(value)
	return nil
}

// NewErrorTrackingIngestionSourceFromValue returns a pointer to a valid ErrorTrackingIngestionSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewErrorTrackingIngestionSourceFromValue(v string) (*ErrorTrackingIngestionSource, error) {
	ev := ErrorTrackingIngestionSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ErrorTrackingIngestionSource: valid values are %v", v, allowedErrorTrackingIngestionSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ErrorTrackingIngestionSource) IsValid() bool {
	for _, existing := range allowedErrorTrackingIngestionSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ErrorTrackingIngestionSource value.
func (v ErrorTrackingIngestionSource) Ptr() *ErrorTrackingIngestionSource {
	return &v
}
