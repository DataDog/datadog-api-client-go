// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OnCallPageReleaseOrigin What snoozed the Page. Only set while the Page is snoozed, together with `release_at`.
// `ack_timeout`: the acknowledgment timeout. `team_rules_active_hours`: the Page was
// triggered outside of the active hours of the team's routing rules. `manual_snooze`:
// a user snoozed the Page.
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
