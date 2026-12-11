// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleType The JSON:API type for notification rules. It is shared with the notification rules endpoints at `/api/v2/security/vulnerabilities/notification_rules`, which read and write the same notification rules as this API.
type FindingNotificationRuleType string

// List of FindingNotificationRuleType.
const (
	FINDINGNOTIFICATIONRULETYPE_NOTIFICATION_RULES FindingNotificationRuleType = "notification_rules"
)

var allowedFindingNotificationRuleTypeEnumValues = []FindingNotificationRuleType{
	FINDINGNOTIFICATIONRULETYPE_NOTIFICATION_RULES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FindingNotificationRuleType) GetAllowedValues() []FindingNotificationRuleType {
	return allowedFindingNotificationRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FindingNotificationRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FindingNotificationRuleType(value)
	return nil
}

// NewFindingNotificationRuleTypeFromValue returns a pointer to a valid FindingNotificationRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFindingNotificationRuleTypeFromValue(v string) (*FindingNotificationRuleType, error) {
	ev := FindingNotificationRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FindingNotificationRuleType: valid values are %v", v, allowedFindingNotificationRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FindingNotificationRuleType) IsValid() bool {
	for _, existing := range allowedFindingNotificationRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FindingNotificationRuleType value.
func (v FindingNotificationRuleType) Ptr() *FindingNotificationRuleType {
	return &v
}
