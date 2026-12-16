// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SteerInvestigationResponseType The resource type for steer investigation responses.
type SteerInvestigationResponseType string

// List of SteerInvestigationResponseType.
const (
	STEERINVESTIGATIONRESPONSETYPE_STEER_INVESTIGATION SteerInvestigationResponseType = "steer_investigation"
)

var allowedSteerInvestigationResponseTypeEnumValues = []SteerInvestigationResponseType{
	STEERINVESTIGATIONRESPONSETYPE_STEER_INVESTIGATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SteerInvestigationResponseType) GetAllowedValues() []SteerInvestigationResponseType {
	return allowedSteerInvestigationResponseTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SteerInvestigationResponseType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SteerInvestigationResponseType(value)
	return nil
}

// NewSteerInvestigationResponseTypeFromValue returns a pointer to a valid SteerInvestigationResponseType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSteerInvestigationResponseTypeFromValue(v string) (*SteerInvestigationResponseType, error) {
	ev := SteerInvestigationResponseType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SteerInvestigationResponseType: valid values are %v", v, allowedSteerInvestigationResponseTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SteerInvestigationResponseType) IsValid() bool {
	for _, existing := range allowedSteerInvestigationResponseTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SteerInvestigationResponseType value.
func (v SteerInvestigationResponseType) Ptr() *SteerInvestigationResponseType {
	return &v
}
