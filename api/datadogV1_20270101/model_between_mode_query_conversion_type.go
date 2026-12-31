// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BetweenModeQueryConversionType Between Mode Query Conversion Type.
type BetweenModeQueryConversionType string

// List of BetweenModeQueryConversionType.
const (
	BETWEENMODEQUERYCONVERSIONTYPE_CONVERSION BetweenModeQueryConversionType = "conversion"
	BETWEENMODEQUERYCONVERSIONTYPE_DROP_OFF   BetweenModeQueryConversionType = "drop-off"
)

var allowedBetweenModeQueryConversionTypeEnumValues = []BetweenModeQueryConversionType{
	BETWEENMODEQUERYCONVERSIONTYPE_CONVERSION,
	BETWEENMODEQUERYCONVERSIONTYPE_DROP_OFF,
}

// GetAllowedValues reeturns the list of possible values.
func (v *BetweenModeQueryConversionType) GetAllowedValues() []BetweenModeQueryConversionType {
	return allowedBetweenModeQueryConversionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BetweenModeQueryConversionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BetweenModeQueryConversionType(value)
	return nil
}

// NewBetweenModeQueryConversionTypeFromValue returns a pointer to a valid BetweenModeQueryConversionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBetweenModeQueryConversionTypeFromValue(v string) (*BetweenModeQueryConversionType, error) {
	ev := BetweenModeQueryConversionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BetweenModeQueryConversionType: valid values are %v", v, allowedBetweenModeQueryConversionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BetweenModeQueryConversionType) IsValid() bool {
	for _, existing := range allowedBetweenModeQueryConversionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BetweenModeQueryConversionType value.
func (v BetweenModeQueryConversionType) Ptr() *BetweenModeQueryConversionType {
	return &v
}
