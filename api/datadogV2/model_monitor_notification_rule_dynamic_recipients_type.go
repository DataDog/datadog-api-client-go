// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorNotificationRuleDynamicRecipientsType How owners are resolved: `team` routes to the teams in the alert's `team` tag,
// and `service` routes to the owners of the service in the alert's `service` tag.
type MonitorNotificationRuleDynamicRecipientsType string

// List of MonitorNotificationRuleDynamicRecipientsType.
const (
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSTYPE_TEAM    MonitorNotificationRuleDynamicRecipientsType = "team"
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSTYPE_SERVICE MonitorNotificationRuleDynamicRecipientsType = "service"
)

var allowedMonitorNotificationRuleDynamicRecipientsTypeEnumValues = []MonitorNotificationRuleDynamicRecipientsType{
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSTYPE_TEAM,
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSTYPE_SERVICE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorNotificationRuleDynamicRecipientsType) GetAllowedValues() []MonitorNotificationRuleDynamicRecipientsType {
	return allowedMonitorNotificationRuleDynamicRecipientsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorNotificationRuleDynamicRecipientsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorNotificationRuleDynamicRecipientsType(value)
	return nil
}

// NewMonitorNotificationRuleDynamicRecipientsTypeFromValue returns a pointer to a valid MonitorNotificationRuleDynamicRecipientsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorNotificationRuleDynamicRecipientsTypeFromValue(v string) (*MonitorNotificationRuleDynamicRecipientsType, error) {
	ev := MonitorNotificationRuleDynamicRecipientsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorNotificationRuleDynamicRecipientsType: valid values are %v", v, allowedMonitorNotificationRuleDynamicRecipientsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorNotificationRuleDynamicRecipientsType) IsValid() bool {
	for _, existing := range allowedMonitorNotificationRuleDynamicRecipientsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorNotificationRuleDynamicRecipientsType value.
func (v MonitorNotificationRuleDynamicRecipientsType) Ptr() *MonitorNotificationRuleDynamicRecipientsType {
	return &v
}
