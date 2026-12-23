// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorSortOrder Sort direction for muted indicators.
type MutedIndicatorSortOrder string

// List of MutedIndicatorSortOrder.
const (
	MUTEDINDICATORSORTORDER_ASC  MutedIndicatorSortOrder = "asc"
	MUTEDINDICATORSORTORDER_DESC MutedIndicatorSortOrder = "desc"
)

var allowedMutedIndicatorSortOrderEnumValues = []MutedIndicatorSortOrder{
	MUTEDINDICATORSORTORDER_ASC,
	MUTEDINDICATORSORTORDER_DESC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MutedIndicatorSortOrder) GetAllowedValues() []MutedIndicatorSortOrder {
	return allowedMutedIndicatorSortOrderEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MutedIndicatorSortOrder) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MutedIndicatorSortOrder(value)
	return nil
}

// NewMutedIndicatorSortOrderFromValue returns a pointer to a valid MutedIndicatorSortOrder
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMutedIndicatorSortOrderFromValue(v string) (*MutedIndicatorSortOrder, error) {
	ev := MutedIndicatorSortOrder(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MutedIndicatorSortOrder: valid values are %v", v, allowedMutedIndicatorSortOrderEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MutedIndicatorSortOrder) IsValid() bool {
	for _, existing := range allowedMutedIndicatorSortOrderEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MutedIndicatorSortOrder value.
func (v MutedIndicatorSortOrder) Ptr() *MutedIndicatorSortOrder {
	return &v
}
