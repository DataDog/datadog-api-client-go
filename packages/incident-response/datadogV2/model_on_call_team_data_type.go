// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OnCallTeamDataType On-Call team resource type.
type OnCallTeamDataType string

// List of OnCallTeamDataType.
const (
	ONCALLTEAMDATATYPE_TEAMS OnCallTeamDataType = "teams"
)

var allowedOnCallTeamDataTypeEnumValues = []OnCallTeamDataType{
	ONCALLTEAMDATATYPE_TEAMS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *OnCallTeamDataType) GetAllowedValues() []OnCallTeamDataType {
	return allowedOnCallTeamDataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *OnCallTeamDataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = OnCallTeamDataType(value)
	return nil
}

// NewOnCallTeamDataTypeFromValue returns a pointer to a valid OnCallTeamDataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewOnCallTeamDataTypeFromValue(v string) (*OnCallTeamDataType, error) {
	ev := OnCallTeamDataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for OnCallTeamDataType: valid values are %v", v, allowedOnCallTeamDataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v OnCallTeamDataType) IsValid() bool {
	for _, existing := range allowedOnCallTeamDataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OnCallTeamDataType value.
func (v OnCallTeamDataType) Ptr() *OnCallTeamDataType {
	return &v
}
