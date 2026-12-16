// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaStatus The current enforcement status of the quota.
// - `ok`: no notification threshold has been crossed.
// - `notified`: a notification threshold has been crossed, but events aren't being limited.
// - `quota_met`: usage has reached the limit, but no sampling or dropping applies yet.
// - `sampling`: the quota is sampling events.
// - `dropping`: the quota is dropping events.
// - `disabled`: the quota isn't enabled.
type TelemetryQuotaStatus string

// List of TelemetryQuotaStatus.
const (
	TELEMETRYQUOTASTATUS_OK        TelemetryQuotaStatus = "ok"
	TELEMETRYQUOTASTATUS_NOTIFIED  TelemetryQuotaStatus = "notified"
	TELEMETRYQUOTASTATUS_QUOTA_MET TelemetryQuotaStatus = "quota_met"
	TELEMETRYQUOTASTATUS_SAMPLING  TelemetryQuotaStatus = "sampling"
	TELEMETRYQUOTASTATUS_DROPPING  TelemetryQuotaStatus = "dropping"
	TELEMETRYQUOTASTATUS_DISABLED  TelemetryQuotaStatus = "disabled"
)

var allowedTelemetryQuotaStatusEnumValues = []TelemetryQuotaStatus{
	TELEMETRYQUOTASTATUS_OK,
	TELEMETRYQUOTASTATUS_NOTIFIED,
	TELEMETRYQUOTASTATUS_QUOTA_MET,
	TELEMETRYQUOTASTATUS_SAMPLING,
	TELEMETRYQUOTASTATUS_DROPPING,
	TELEMETRYQUOTASTATUS_DISABLED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TelemetryQuotaStatus) GetAllowedValues() []TelemetryQuotaStatus {
	return allowedTelemetryQuotaStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TelemetryQuotaStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TelemetryQuotaStatus(value)
	return nil
}

// NewTelemetryQuotaStatusFromValue returns a pointer to a valid TelemetryQuotaStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTelemetryQuotaStatusFromValue(v string) (*TelemetryQuotaStatus, error) {
	ev := TelemetryQuotaStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TelemetryQuotaStatus: valid values are %v", v, allowedTelemetryQuotaStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TelemetryQuotaStatus) IsValid() bool {
	for _, existing := range allowedTelemetryQuotaStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TelemetryQuotaStatus value.
func (v TelemetryQuotaStatus) Ptr() *TelemetryQuotaStatus {
	return &v
}
