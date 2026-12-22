// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TeamRemappingType Team remapping resource type.
type TeamRemappingType string

// List of TeamRemappingType.
const (
	TEAMREMAPPINGTYPE_TEAM_REMAPPING TeamRemappingType = "team_remapping"
)

var allowedTeamRemappingTypeEnumValues = []TeamRemappingType{
	TEAMREMAPPINGTYPE_TEAM_REMAPPING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TeamRemappingType) GetAllowedValues() []TeamRemappingType {
	return allowedTeamRemappingTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TeamRemappingType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TeamRemappingType(value)
	return nil
}

// NewTeamRemappingTypeFromValue returns a pointer to a valid TeamRemappingType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTeamRemappingTypeFromValue(v string) (*TeamRemappingType, error) {
	ev := TeamRemappingType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TeamRemappingType: valid values are %v", v, allowedTeamRemappingTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TeamRemappingType) IsValid() bool {
	for _, existing := range allowedTeamRemappingTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TeamRemappingType value.
func (v TeamRemappingType) Ptr() *TeamRemappingType {
	return &v
}
