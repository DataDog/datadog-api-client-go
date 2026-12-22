// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyType The source of a signal grouping strategy.
type SignalGroupingStrategyType string

// List of SignalGroupingStrategyType.
const (
	SIGNALGROUPINGSTRATEGYTYPE_SYSTEM_DEFINED SignalGroupingStrategyType = "system_defined"
	SIGNALGROUPINGSTRATEGYTYPE_USER_DEFINED   SignalGroupingStrategyType = "user_defined"
)

var allowedSignalGroupingStrategyTypeEnumValues = []SignalGroupingStrategyType{
	SIGNALGROUPINGSTRATEGYTYPE_SYSTEM_DEFINED,
	SIGNALGROUPINGSTRATEGYTYPE_USER_DEFINED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SignalGroupingStrategyType) GetAllowedValues() []SignalGroupingStrategyType {
	return allowedSignalGroupingStrategyTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SignalGroupingStrategyType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SignalGroupingStrategyType(value)
	return nil
}

// NewSignalGroupingStrategyTypeFromValue returns a pointer to a valid SignalGroupingStrategyType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSignalGroupingStrategyTypeFromValue(v string) (*SignalGroupingStrategyType, error) {
	ev := SignalGroupingStrategyType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SignalGroupingStrategyType: valid values are %v", v, allowedSignalGroupingStrategyTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SignalGroupingStrategyType) IsValid() bool {
	for _, existing := range allowedSignalGroupingStrategyTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SignalGroupingStrategyType value.
func (v SignalGroupingStrategyType) Ptr() *SignalGroupingStrategyType {
	return &v
}
