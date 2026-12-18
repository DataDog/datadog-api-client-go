// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleLastStatus The most recent completed execution's status on the current compatible version. Null if no execution is recorded for that version.
type SecurityMonitoringScheduledRuleLastStatus string

// List of SecurityMonitoringScheduledRuleLastStatus.
const (
	SECURITYMONITORINGSCHEDULEDRULELASTSTATUS_SUCCESS SecurityMonitoringScheduledRuleLastStatus = "success"
	SECURITYMONITORINGSCHEDULEDRULELASTSTATUS_FAILED  SecurityMonitoringScheduledRuleLastStatus = "failed"
)

var allowedSecurityMonitoringScheduledRuleLastStatusEnumValues = []SecurityMonitoringScheduledRuleLastStatus{
	SECURITYMONITORINGSCHEDULEDRULELASTSTATUS_SUCCESS,
	SECURITYMONITORINGSCHEDULEDRULELASTSTATUS_FAILED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringScheduledRuleLastStatus) GetAllowedValues() []SecurityMonitoringScheduledRuleLastStatus {
	return allowedSecurityMonitoringScheduledRuleLastStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringScheduledRuleLastStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringScheduledRuleLastStatus(value)
	return nil
}

// NewSecurityMonitoringScheduledRuleLastStatusFromValue returns a pointer to a valid SecurityMonitoringScheduledRuleLastStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringScheduledRuleLastStatusFromValue(v string) (*SecurityMonitoringScheduledRuleLastStatus, error) {
	ev := SecurityMonitoringScheduledRuleLastStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringScheduledRuleLastStatus: valid values are %v", v, allowedSecurityMonitoringScheduledRuleLastStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringScheduledRuleLastStatus) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringScheduledRuleLastStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringScheduledRuleLastStatus value.
func (v SecurityMonitoringScheduledRuleLastStatus) Ptr() *SecurityMonitoringScheduledRuleLastStatus {
	return &v
}

// NullableSecurityMonitoringScheduledRuleLastStatus handles when a null is used for SecurityMonitoringScheduledRuleLastStatus.
type NullableSecurityMonitoringScheduledRuleLastStatus struct {
	value *SecurityMonitoringScheduledRuleLastStatus
	isSet bool
}

// Get returns the associated value.
func (v NullableSecurityMonitoringScheduledRuleLastStatus) Get() *SecurityMonitoringScheduledRuleLastStatus {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableSecurityMonitoringScheduledRuleLastStatus) Set(val *SecurityMonitoringScheduledRuleLastStatus) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableSecurityMonitoringScheduledRuleLastStatus) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag.
func (v *NullableSecurityMonitoringScheduledRuleLastStatus) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableSecurityMonitoringScheduledRuleLastStatus initializes the struct as if Set has been called.
func NewNullableSecurityMonitoringScheduledRuleLastStatus(val *SecurityMonitoringScheduledRuleLastStatus) *NullableSecurityMonitoringScheduledRuleLastStatus {
	return &NullableSecurityMonitoringScheduledRuleLastStatus{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableSecurityMonitoringScheduledRuleLastStatus) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableSecurityMonitoringScheduledRuleLastStatus) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return datadog.Unmarshal(src, &v.value)
}
