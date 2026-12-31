// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SunburstKnownLegendTableType Type discriminator.
type SunburstKnownLegendTableType string

// List of SunburstKnownLegendTableType.
const (
	SUNBURSTKNOWNLEGENDTABLETYPE_TABLE SunburstKnownLegendTableType = "table"
)

var allowedSunburstKnownLegendTableTypeEnumValues = []SunburstKnownLegendTableType{
	SUNBURSTKNOWNLEGENDTABLETYPE_TABLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SunburstKnownLegendTableType) GetAllowedValues() []SunburstKnownLegendTableType {
	return allowedSunburstKnownLegendTableTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SunburstKnownLegendTableType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SunburstKnownLegendTableType(value)
	return nil
}

// NewSunburstKnownLegendTableTypeFromValue returns a pointer to a valid SunburstKnownLegendTableType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSunburstKnownLegendTableTypeFromValue(v string) (*SunburstKnownLegendTableType, error) {
	ev := SunburstKnownLegendTableType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SunburstKnownLegendTableType: valid values are %v", v, allowedSunburstKnownLegendTableTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SunburstKnownLegendTableType) IsValid() bool {
	for _, existing := range allowedSunburstKnownLegendTableTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SunburstKnownLegendTableType value.
func (v SunburstKnownLegendTableType) Ptr() *SunburstKnownLegendTableType {
	return &v
}
