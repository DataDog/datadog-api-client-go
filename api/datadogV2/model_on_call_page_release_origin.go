// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OnCallPageReleaseOrigin Why the Page has a scheduled release or re-trigger. Read together with `release_at`.
// Set with `release_at` while a support-hours hold, manual snooze, or acknowledgment re-trigger timer
// is active in the Page state. Both fields are omitted when none of these states is active.
//
//   - `team_rules_active_hours`: Execution of the routing rule's policy is held until the next
//     support-hours window unless a user releases it earlier. Other routing actions can run immediately.
//   - `manual_snooze`: A user snoozed the Page.
//   - `ack_timeout`: An acknowledgment timeout re-triggers the Page. This value does not indicate an
//     initial support-hours hold or confirm notification delivery.
type OnCallPageReleaseOrigin string

// List of OnCallPageReleaseOrigin.
const (
	ONCALLPAGERELEASEORIGIN_ACK_TIMEOUT             OnCallPageReleaseOrigin = "ack_timeout"
	ONCALLPAGERELEASEORIGIN_TEAM_RULES_ACTIVE_HOURS OnCallPageReleaseOrigin = "team_rules_active_hours"
	ONCALLPAGERELEASEORIGIN_MANUAL_SNOOZE           OnCallPageReleaseOrigin = "manual_snooze"
)

var allowedOnCallPageReleaseOriginEnumValues = []OnCallPageReleaseOrigin{
	ONCALLPAGERELEASEORIGIN_ACK_TIMEOUT,
	ONCALLPAGERELEASEORIGIN_TEAM_RULES_ACTIVE_HOURS,
	ONCALLPAGERELEASEORIGIN_MANUAL_SNOOZE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *OnCallPageReleaseOrigin) GetAllowedValues() []OnCallPageReleaseOrigin {
	return allowedOnCallPageReleaseOriginEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *OnCallPageReleaseOrigin) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = OnCallPageReleaseOrigin(value)
	return nil
}

// NewOnCallPageReleaseOriginFromValue returns a pointer to a valid OnCallPageReleaseOrigin
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewOnCallPageReleaseOriginFromValue(v string) (*OnCallPageReleaseOrigin, error) {
	ev := OnCallPageReleaseOrigin(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for OnCallPageReleaseOrigin: valid values are %v", v, allowedOnCallPageReleaseOriginEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v OnCallPageReleaseOrigin) IsValid() bool {
	for _, existing := range allowedOnCallPageReleaseOriginEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OnCallPageReleaseOrigin value.
func (v OnCallPageReleaseOrigin) Ptr() *OnCallPageReleaseOrigin {
	return &v
}
