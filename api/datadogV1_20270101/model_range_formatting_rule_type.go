// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RangeFormattingRuleType Type discriminator.
type RangeFormattingRuleType string

// List of RangeFormattingRuleType.
const (
	RANGEFORMATTINGRULETYPE_RANGE RangeFormattingRuleType = "range"
)

var allowedRangeFormattingRuleTypeEnumValues = []RangeFormattingRuleType{
	RANGEFORMATTINGRULETYPE_RANGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RangeFormattingRuleType) GetAllowedValues() []RangeFormattingRuleType {
	return allowedRangeFormattingRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RangeFormattingRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RangeFormattingRuleType(value)
	return nil
}

// NewRangeFormattingRuleTypeFromValue returns a pointer to a valid RangeFormattingRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRangeFormattingRuleTypeFromValue(v string) (*RangeFormattingRuleType, error) {
	ev := RangeFormattingRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RangeFormattingRuleType: valid values are %v", v, allowedRangeFormattingRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RangeFormattingRuleType) IsValid() bool {
	for _, existing := range allowedRangeFormattingRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RangeFormattingRuleType value.
func (v RangeFormattingRuleType) Ptr() *RangeFormattingRuleType {
	return &v
}
