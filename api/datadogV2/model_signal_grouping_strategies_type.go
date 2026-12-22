// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategiesType The signal grouping strategy resource type.
type SignalGroupingStrategiesType string

// List of SignalGroupingStrategiesType.
const (
	SIGNALGROUPINGSTRATEGIESTYPE_SIGNAL_GROUPING_STRATEGIES SignalGroupingStrategiesType = "signal_grouping_strategies"
)

var allowedSignalGroupingStrategiesTypeEnumValues = []SignalGroupingStrategiesType{
	SIGNALGROUPINGSTRATEGIESTYPE_SIGNAL_GROUPING_STRATEGIES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SignalGroupingStrategiesType) GetAllowedValues() []SignalGroupingStrategiesType {
	return allowedSignalGroupingStrategiesTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SignalGroupingStrategiesType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SignalGroupingStrategiesType(value)
	return nil
}

// NewSignalGroupingStrategiesTypeFromValue returns a pointer to a valid SignalGroupingStrategiesType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSignalGroupingStrategiesTypeFromValue(v string) (*SignalGroupingStrategiesType, error) {
	ev := SignalGroupingStrategiesType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SignalGroupingStrategiesType: valid values are %v", v, allowedSignalGroupingStrategiesTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SignalGroupingStrategiesType) IsValid() bool {
	for _, existing := range allowedSignalGroupingStrategiesTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SignalGroupingStrategiesType value.
func (v SignalGroupingStrategiesType) Ptr() *SignalGroupingStrategiesType {
	return &v
}
