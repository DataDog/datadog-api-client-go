// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorSortField Field to sort muted indicators by.
type MutedIndicatorSortField string

// List of MutedIndicatorSortField.
const (
	MUTEDINDICATORSORTFIELD_INDICATOR      MutedIndicatorSortField = "indicator"
	MUTEDINDICATORSORTFIELD_INDICATOR_TYPE MutedIndicatorSortField = "indicator_type"
	MUTEDINDICATORSORTFIELD_SOURCE         MutedIndicatorSortField = "source"
	MUTEDINDICATORSORTFIELD_REASON         MutedIndicatorSortField = "reason"
)

var allowedMutedIndicatorSortFieldEnumValues = []MutedIndicatorSortField{
	MUTEDINDICATORSORTFIELD_INDICATOR,
	MUTEDINDICATORSORTFIELD_INDICATOR_TYPE,
	MUTEDINDICATORSORTFIELD_SOURCE,
	MUTEDINDICATORSORTFIELD_REASON,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MutedIndicatorSortField) GetAllowedValues() []MutedIndicatorSortField {
	return allowedMutedIndicatorSortFieldEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MutedIndicatorSortField) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MutedIndicatorSortField(value)
	return nil
}

// NewMutedIndicatorSortFieldFromValue returns a pointer to a valid MutedIndicatorSortField
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMutedIndicatorSortFieldFromValue(v string) (*MutedIndicatorSortField, error) {
	ev := MutedIndicatorSortField(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MutedIndicatorSortField: valid values are %v", v, allowedMutedIndicatorSortFieldEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MutedIndicatorSortField) IsValid() bool {
	for _, existing := range allowedMutedIndicatorSortFieldEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MutedIndicatorSortField value.
func (v MutedIndicatorSortField) Ptr() *MutedIndicatorSortField {
	return &v
}
