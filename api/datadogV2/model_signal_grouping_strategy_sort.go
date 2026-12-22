// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategySort Field and direction used to sort signal grouping strategies.
type SignalGroupingStrategySort string

// List of SignalGroupingStrategySort.
const (
	SIGNALGROUPINGSTRATEGYSORT_NAME_ASCENDING           SignalGroupingStrategySort = "name"
	SIGNALGROUPINGSTRATEGYSORT_NAME_DESCENDING          SignalGroupingStrategySort = "-name"
	SIGNALGROUPINGSTRATEGYSORT_UPDATED_AT_ASCENDING     SignalGroupingStrategySort = "updated_at"
	SIGNALGROUPINGSTRATEGYSORT_UPDATED_AT_DESCENDING    SignalGroupingStrategySort = "-updated_at"
	SIGNALGROUPINGSTRATEGYSORT_CREATED_AT_ASCENDING     SignalGroupingStrategySort = "created_at"
	SIGNALGROUPINGSTRATEGYSORT_CREATED_AT_DESCENDING    SignalGroupingStrategySort = "-created_at"
	SIGNALGROUPINGSTRATEGYSORT_STRATEGY_TYPE_ASCENDING  SignalGroupingStrategySort = "strategy_type"
	SIGNALGROUPINGSTRATEGYSORT_STRATEGY_TYPE_DESCENDING SignalGroupingStrategySort = "-strategy_type"
	SIGNALGROUPINGSTRATEGYSORT_LOOKBACK_ASCENDING       SignalGroupingStrategySort = "lookback"
	SIGNALGROUPINGSTRATEGYSORT_LOOKBACK_DESCENDING      SignalGroupingStrategySort = "-lookback"
)

var allowedSignalGroupingStrategySortEnumValues = []SignalGroupingStrategySort{
	SIGNALGROUPINGSTRATEGYSORT_NAME_ASCENDING,
	SIGNALGROUPINGSTRATEGYSORT_NAME_DESCENDING,
	SIGNALGROUPINGSTRATEGYSORT_UPDATED_AT_ASCENDING,
	SIGNALGROUPINGSTRATEGYSORT_UPDATED_AT_DESCENDING,
	SIGNALGROUPINGSTRATEGYSORT_CREATED_AT_ASCENDING,
	SIGNALGROUPINGSTRATEGYSORT_CREATED_AT_DESCENDING,
	SIGNALGROUPINGSTRATEGYSORT_STRATEGY_TYPE_ASCENDING,
	SIGNALGROUPINGSTRATEGYSORT_STRATEGY_TYPE_DESCENDING,
	SIGNALGROUPINGSTRATEGYSORT_LOOKBACK_ASCENDING,
	SIGNALGROUPINGSTRATEGYSORT_LOOKBACK_DESCENDING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SignalGroupingStrategySort) GetAllowedValues() []SignalGroupingStrategySort {
	return allowedSignalGroupingStrategySortEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SignalGroupingStrategySort) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SignalGroupingStrategySort(value)
	return nil
}

// NewSignalGroupingStrategySortFromValue returns a pointer to a valid SignalGroupingStrategySort
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSignalGroupingStrategySortFromValue(v string) (*SignalGroupingStrategySort, error) {
	ev := SignalGroupingStrategySort(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SignalGroupingStrategySort: valid values are %v", v, allowedSignalGroupingStrategySortEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SignalGroupingStrategySort) IsValid() bool {
	for _, existing := range allowedSignalGroupingStrategySortEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SignalGroupingStrategySort value.
func (v SignalGroupingStrategySort) Ptr() *SignalGroupingStrategySort {
	return &v
}
