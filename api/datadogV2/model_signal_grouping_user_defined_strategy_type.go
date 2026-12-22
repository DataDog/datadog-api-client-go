// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingUserDefinedStrategyType The strategy type. Only `user_defined` is accepted.
type SignalGroupingUserDefinedStrategyType string

// List of SignalGroupingUserDefinedStrategyType.
const (
	SIGNALGROUPINGUSERDEFINEDSTRATEGYTYPE_USER_DEFINED SignalGroupingUserDefinedStrategyType = "user_defined"
)

var allowedSignalGroupingUserDefinedStrategyTypeEnumValues = []SignalGroupingUserDefinedStrategyType{
	SIGNALGROUPINGUSERDEFINEDSTRATEGYTYPE_USER_DEFINED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SignalGroupingUserDefinedStrategyType) GetAllowedValues() []SignalGroupingUserDefinedStrategyType {
	return allowedSignalGroupingUserDefinedStrategyTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SignalGroupingUserDefinedStrategyType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SignalGroupingUserDefinedStrategyType(value)
	return nil
}

// NewSignalGroupingUserDefinedStrategyTypeFromValue returns a pointer to a valid SignalGroupingUserDefinedStrategyType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSignalGroupingUserDefinedStrategyTypeFromValue(v string) (*SignalGroupingUserDefinedStrategyType, error) {
	ev := SignalGroupingUserDefinedStrategyType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SignalGroupingUserDefinedStrategyType: valid values are %v", v, allowedSignalGroupingUserDefinedStrategyTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SignalGroupingUserDefinedStrategyType) IsValid() bool {
	for _, existing := range allowedSignalGroupingUserDefinedStrategyTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SignalGroupingUserDefinedStrategyType value.
func (v SignalGroupingUserDefinedStrategyType) Ptr() *SignalGroupingUserDefinedStrategyType {
	return &v
}
