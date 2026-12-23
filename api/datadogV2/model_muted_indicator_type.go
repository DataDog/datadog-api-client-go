// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorType Muted indicator resource type.
type MutedIndicatorType string

// List of MutedIndicatorType.
const (
	MUTEDINDICATORTYPE_MUTED_INDICATOR MutedIndicatorType = "muted-indicator"
)

var allowedMutedIndicatorTypeEnumValues = []MutedIndicatorType{
	MUTEDINDICATORTYPE_MUTED_INDICATOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MutedIndicatorType) GetAllowedValues() []MutedIndicatorType {
	return allowedMutedIndicatorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MutedIndicatorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MutedIndicatorType(value)
	return nil
}

// NewMutedIndicatorTypeFromValue returns a pointer to a valid MutedIndicatorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMutedIndicatorTypeFromValue(v string) (*MutedIndicatorType, error) {
	ev := MutedIndicatorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MutedIndicatorType: valid values are %v", v, allowedMutedIndicatorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MutedIndicatorType) IsValid() bool {
	for _, existing := range allowedMutedIndicatorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MutedIndicatorType value.
func (v MutedIndicatorType) Ptr() *MutedIndicatorType {
	return &v
}
