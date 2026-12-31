// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ChangeDurationCustomTimeframeType Type discriminator.
type ChangeDurationCustomTimeframeType string

// List of ChangeDurationCustomTimeframeType.
const (
	CHANGEDURATIONCUSTOMTIMEFRAMETYPE_CUSTOM_TIMEFRAME ChangeDurationCustomTimeframeType = "custom_timeframe"
)

var allowedChangeDurationCustomTimeframeTypeEnumValues = []ChangeDurationCustomTimeframeType{
	CHANGEDURATIONCUSTOMTIMEFRAMETYPE_CUSTOM_TIMEFRAME,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ChangeDurationCustomTimeframeType) GetAllowedValues() []ChangeDurationCustomTimeframeType {
	return allowedChangeDurationCustomTimeframeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ChangeDurationCustomTimeframeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ChangeDurationCustomTimeframeType(value)
	return nil
}

// NewChangeDurationCustomTimeframeTypeFromValue returns a pointer to a valid ChangeDurationCustomTimeframeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewChangeDurationCustomTimeframeTypeFromValue(v string) (*ChangeDurationCustomTimeframeType, error) {
	ev := ChangeDurationCustomTimeframeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ChangeDurationCustomTimeframeType: valid values are %v", v, allowedChangeDurationCustomTimeframeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ChangeDurationCustomTimeframeType) IsValid() bool {
	for _, existing := range allowedChangeDurationCustomTimeframeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ChangeDurationCustomTimeframeType value.
func (v ChangeDurationCustomTimeframeType) Ptr() *ChangeDurationCustomTimeframeType {
	return &v
}
