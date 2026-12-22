// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TeamRemappingStatus Current lifecycle status of a team remapping. Internal pending remappings are never exposed.
type TeamRemappingStatus string

// List of TeamRemappingStatus.
const (
	TEAMREMAPPINGSTATUS_ACTIVE TeamRemappingStatus = "active"
	TEAMREMAPPINGSTATUS_ENDED  TeamRemappingStatus = "ended"
)

var allowedTeamRemappingStatusEnumValues = []TeamRemappingStatus{
	TEAMREMAPPINGSTATUS_ACTIVE,
	TEAMREMAPPINGSTATUS_ENDED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TeamRemappingStatus) GetAllowedValues() []TeamRemappingStatus {
	return allowedTeamRemappingStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TeamRemappingStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TeamRemappingStatus(value)
	return nil
}

// NewTeamRemappingStatusFromValue returns a pointer to a valid TeamRemappingStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTeamRemappingStatusFromValue(v string) (*TeamRemappingStatus, error) {
	ev := TeamRemappingStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TeamRemappingStatus: valid values are %v", v, allowedTeamRemappingStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TeamRemappingStatus) IsValid() bool {
	for _, existing := range allowedTeamRemappingStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TeamRemappingStatus value.
func (v TeamRemappingStatus) Ptr() *TeamRemappingStatus {
	return &v
}
