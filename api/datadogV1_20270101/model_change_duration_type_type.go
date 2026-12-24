// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ChangeDurationTypeType Type discriminator.
type ChangeDurationTypeType string

// List of ChangeDurationTypeType.
const (
	CHANGEDURATIONTYPETYPE_PREVIOUS_TIMEFRAME ChangeDurationTypeType = "previous_timeframe"
	CHANGEDURATIONTYPETYPE_PREVIOUS_DAY       ChangeDurationTypeType = "previous_day"
	CHANGEDURATIONTYPETYPE_PREVIOUS_WEEK      ChangeDurationTypeType = "previous_week"
	CHANGEDURATIONTYPETYPE_PREVIOUS_MONTH     ChangeDurationTypeType = "previous_month"
)

var allowedChangeDurationTypeTypeEnumValues = []ChangeDurationTypeType{
	CHANGEDURATIONTYPETYPE_PREVIOUS_TIMEFRAME,
	CHANGEDURATIONTYPETYPE_PREVIOUS_DAY,
	CHANGEDURATIONTYPETYPE_PREVIOUS_WEEK,
	CHANGEDURATIONTYPETYPE_PREVIOUS_MONTH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ChangeDurationTypeType) GetAllowedValues() []ChangeDurationTypeType {
	return allowedChangeDurationTypeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ChangeDurationTypeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ChangeDurationTypeType(value)
	return nil
}

// NewChangeDurationTypeTypeFromValue returns a pointer to a valid ChangeDurationTypeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewChangeDurationTypeTypeFromValue(v string) (*ChangeDurationTypeType, error) {
	ev := ChangeDurationTypeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ChangeDurationTypeType: valid values are %v", v, allowedChangeDurationTypeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ChangeDurationTypeType) IsValid() bool {
	for _, existing := range allowedChangeDurationTypeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ChangeDurationTypeType value.
func (v ChangeDurationTypeType) Ptr() *ChangeDurationTypeType {
	return &v
}
