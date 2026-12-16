// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaOrigin The telemetry source the quota applies to. Set when the quota is created; it can't be changed.
type TelemetryQuotaOrigin string

// List of TelemetryQuotaOrigin.
const (
	TELEMETRYQUOTAORIGIN_LOGS    TelemetryQuotaOrigin = "logs"
	TELEMETRYQUOTAORIGIN_SPANS   TelemetryQuotaOrigin = "spans"
	TELEMETRYQUOTAORIGIN_METRICS TelemetryQuotaOrigin = "metrics"
)

var allowedTelemetryQuotaOriginEnumValues = []TelemetryQuotaOrigin{
	TELEMETRYQUOTAORIGIN_LOGS,
	TELEMETRYQUOTAORIGIN_SPANS,
	TELEMETRYQUOTAORIGIN_METRICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TelemetryQuotaOrigin) GetAllowedValues() []TelemetryQuotaOrigin {
	return allowedTelemetryQuotaOriginEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TelemetryQuotaOrigin) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TelemetryQuotaOrigin(value)
	return nil
}

// NewTelemetryQuotaOriginFromValue returns a pointer to a valid TelemetryQuotaOrigin
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTelemetryQuotaOriginFromValue(v string) (*TelemetryQuotaOrigin, error) {
	ev := TelemetryQuotaOrigin(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TelemetryQuotaOrigin: valid values are %v", v, allowedTelemetryQuotaOriginEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TelemetryQuotaOrigin) IsValid() bool {
	for _, existing := range allowedTelemetryQuotaOriginEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TelemetryQuotaOrigin value.
func (v TelemetryQuotaOrigin) Ptr() *TelemetryQuotaOrigin {
	return &v
}
