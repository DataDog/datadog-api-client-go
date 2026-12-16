// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaType JSON:API resource type for a telemetry quota.
type TelemetryQuotaType string

// List of TelemetryQuotaType.
const (
	TELEMETRYQUOTATYPE_TELEMETRY_QUOTA TelemetryQuotaType = "telemetry_quota"
)

var allowedTelemetryQuotaTypeEnumValues = []TelemetryQuotaType{
	TELEMETRYQUOTATYPE_TELEMETRY_QUOTA,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TelemetryQuotaType) GetAllowedValues() []TelemetryQuotaType {
	return allowedTelemetryQuotaTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TelemetryQuotaType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TelemetryQuotaType(value)
	return nil
}

// NewTelemetryQuotaTypeFromValue returns a pointer to a valid TelemetryQuotaType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTelemetryQuotaTypeFromValue(v string) (*TelemetryQuotaType, error) {
	ev := TelemetryQuotaType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TelemetryQuotaType: valid values are %v", v, allowedTelemetryQuotaTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TelemetryQuotaType) IsValid() bool {
	for _, existing := range allowedTelemetryQuotaTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TelemetryQuotaType value.
func (v TelemetryQuotaType) Ptr() *TelemetryQuotaType {
	return &v
}
