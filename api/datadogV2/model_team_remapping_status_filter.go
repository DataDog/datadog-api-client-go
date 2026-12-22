// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TeamRemappingStatusFilter Filter team remappings by lifecycle status. Defaults to `active`.
type TeamRemappingStatusFilter string

// List of TeamRemappingStatusFilter.
const (
	TEAMREMAPPINGSTATUSFILTER_ACTIVE TeamRemappingStatusFilter = "active"
	TEAMREMAPPINGSTATUSFILTER_ENDED  TeamRemappingStatusFilter = "ended"
	TEAMREMAPPINGSTATUSFILTER_ALL    TeamRemappingStatusFilter = "all"
)

var allowedTeamRemappingStatusFilterEnumValues = []TeamRemappingStatusFilter{
	TEAMREMAPPINGSTATUSFILTER_ACTIVE,
	TEAMREMAPPINGSTATUSFILTER_ENDED,
	TEAMREMAPPINGSTATUSFILTER_ALL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TeamRemappingStatusFilter) GetAllowedValues() []TeamRemappingStatusFilter {
	return allowedTeamRemappingStatusFilterEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TeamRemappingStatusFilter) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TeamRemappingStatusFilter(value)
	return nil
}

// NewTeamRemappingStatusFilterFromValue returns a pointer to a valid TeamRemappingStatusFilter
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTeamRemappingStatusFilterFromValue(v string) (*TeamRemappingStatusFilter, error) {
	ev := TeamRemappingStatusFilter(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TeamRemappingStatusFilter: valid values are %v", v, allowedTeamRemappingStatusFilterEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TeamRemappingStatusFilter) IsValid() bool {
	for _, existing := range allowedTeamRemappingStatusFilterEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TeamRemappingStatusFilter value.
func (v TeamRemappingStatusFilter) Ptr() *TeamRemappingStatusFilter {
	return &v
}
