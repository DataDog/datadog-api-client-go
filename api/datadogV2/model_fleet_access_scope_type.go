// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetAccessScopeType The type of the access scope resource.
type FleetAccessScopeType string

// List of FleetAccessScopeType.
const (
	FLEETACCESSSCOPETYPE_ACCESS_SCOPE FleetAccessScopeType = "access_scope"
)

var allowedFleetAccessScopeTypeEnumValues = []FleetAccessScopeType{
	FLEETACCESSSCOPETYPE_ACCESS_SCOPE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FleetAccessScopeType) GetAllowedValues() []FleetAccessScopeType {
	return allowedFleetAccessScopeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FleetAccessScopeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FleetAccessScopeType(value)
	return nil
}

// NewFleetAccessScopeTypeFromValue returns a pointer to a valid FleetAccessScopeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFleetAccessScopeTypeFromValue(v string) (*FleetAccessScopeType, error) {
	ev := FleetAccessScopeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FleetAccessScopeType: valid values are %v", v, allowedFleetAccessScopeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FleetAccessScopeType) IsValid() bool {
	for _, existing := range allowedFleetAccessScopeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FleetAccessScopeType value.
func (v FleetAccessScopeType) Ptr() *FleetAccessScopeType {
	return &v
}
