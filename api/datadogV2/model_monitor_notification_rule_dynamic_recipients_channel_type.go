// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorNotificationRuleDynamicRecipientsChannelType A notification channel type that dynamic recipients can route to.
type MonitorNotificationRuleDynamicRecipientsChannelType string

// List of MonitorNotificationRuleDynamicRecipientsChannelType.
const (
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_SLACK           MonitorNotificationRuleDynamicRecipientsChannelType = "slack"
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_EMAIL           MonitorNotificationRuleDynamicRecipientsChannelType = "email"
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_MICROSOFT_TEAMS MonitorNotificationRuleDynamicRecipientsChannelType = "microsoft-teams"
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_PAGERDUTY       MonitorNotificationRuleDynamicRecipientsChannelType = "pagerduty"
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_SERVICENOW      MonitorNotificationRuleDynamicRecipientsChannelType = "servicenow"
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_ONCALL          MonitorNotificationRuleDynamicRecipientsChannelType = "oncall"
)

var allowedMonitorNotificationRuleDynamicRecipientsChannelTypeEnumValues = []MonitorNotificationRuleDynamicRecipientsChannelType{
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_SLACK,
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_EMAIL,
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_MICROSOFT_TEAMS,
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_PAGERDUTY,
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_SERVICENOW,
	MONITORNOTIFICATIONRULEDYNAMICRECIPIENTSCHANNELTYPE_ONCALL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorNotificationRuleDynamicRecipientsChannelType) GetAllowedValues() []MonitorNotificationRuleDynamicRecipientsChannelType {
	return allowedMonitorNotificationRuleDynamicRecipientsChannelTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorNotificationRuleDynamicRecipientsChannelType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorNotificationRuleDynamicRecipientsChannelType(value)
	return nil
}

// NewMonitorNotificationRuleDynamicRecipientsChannelTypeFromValue returns a pointer to a valid MonitorNotificationRuleDynamicRecipientsChannelType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorNotificationRuleDynamicRecipientsChannelTypeFromValue(v string) (*MonitorNotificationRuleDynamicRecipientsChannelType, error) {
	ev := MonitorNotificationRuleDynamicRecipientsChannelType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorNotificationRuleDynamicRecipientsChannelType: valid values are %v", v, allowedMonitorNotificationRuleDynamicRecipientsChannelTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorNotificationRuleDynamicRecipientsChannelType) IsValid() bool {
	for _, existing := range allowedMonitorNotificationRuleDynamicRecipientsChannelTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorNotificationRuleDynamicRecipientsChannelType value.
func (v MonitorNotificationRuleDynamicRecipientsChannelType) Ptr() *MonitorNotificationRuleDynamicRecipientsChannelType {
	return &v
}
