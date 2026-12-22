// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyListPageType The pagination style.
type SignalGroupingStrategyListPageType string

// List of SignalGroupingStrategyListPageType.
const (
	SIGNALGROUPINGSTRATEGYLISTPAGETYPE_NUMBER_SIZE SignalGroupingStrategyListPageType = "number_size"
)

var allowedSignalGroupingStrategyListPageTypeEnumValues = []SignalGroupingStrategyListPageType{
	SIGNALGROUPINGSTRATEGYLISTPAGETYPE_NUMBER_SIZE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SignalGroupingStrategyListPageType) GetAllowedValues() []SignalGroupingStrategyListPageType {
	return allowedSignalGroupingStrategyListPageTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SignalGroupingStrategyListPageType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SignalGroupingStrategyListPageType(value)
	return nil
}

// NewSignalGroupingStrategyListPageTypeFromValue returns a pointer to a valid SignalGroupingStrategyListPageType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSignalGroupingStrategyListPageTypeFromValue(v string) (*SignalGroupingStrategyListPageType, error) {
	ev := SignalGroupingStrategyListPageType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SignalGroupingStrategyListPageType: valid values are %v", v, allowedSignalGroupingStrategyListPageTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SignalGroupingStrategyListPageType) IsValid() bool {
	for _, existing := range allowedSignalGroupingStrategyListPageTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SignalGroupingStrategyListPageType value.
func (v SignalGroupingStrategyListPageType) Ptr() *SignalGroupingStrategyListPageType {
	return &v
}
