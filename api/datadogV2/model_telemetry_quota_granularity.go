// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaGranularity The length of the quota window: `daily` or `monthly`. Set when the quota is created; it
// can't be changed.
type TelemetryQuotaGranularity string

// List of TelemetryQuotaGranularity.
const (
	TELEMETRYQUOTAGRANULARITY_DAILY   TelemetryQuotaGranularity = "daily"
	TELEMETRYQUOTAGRANULARITY_MONTHLY TelemetryQuotaGranularity = "monthly"
)

var allowedTelemetryQuotaGranularityEnumValues = []TelemetryQuotaGranularity{
	TELEMETRYQUOTAGRANULARITY_DAILY,
	TELEMETRYQUOTAGRANULARITY_MONTHLY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TelemetryQuotaGranularity) GetAllowedValues() []TelemetryQuotaGranularity {
	return allowedTelemetryQuotaGranularityEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TelemetryQuotaGranularity) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TelemetryQuotaGranularity(value)
	return nil
}

// NewTelemetryQuotaGranularityFromValue returns a pointer to a valid TelemetryQuotaGranularity
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTelemetryQuotaGranularityFromValue(v string) (*TelemetryQuotaGranularity, error) {
	ev := TelemetryQuotaGranularity(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TelemetryQuotaGranularity: valid values are %v", v, allowedTelemetryQuotaGranularityEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TelemetryQuotaGranularity) IsValid() bool {
	for _, existing := range allowedTelemetryQuotaGranularityEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TelemetryQuotaGranularity value.
func (v TelemetryQuotaGranularity) Ptr() *TelemetryQuotaGranularity {
	return &v
}
