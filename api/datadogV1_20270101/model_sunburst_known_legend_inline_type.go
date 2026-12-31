// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SunburstKnownLegendInlineType Type discriminator.
type SunburstKnownLegendInlineType string

// List of SunburstKnownLegendInlineType.
const (
	SUNBURSTKNOWNLEGENDINLINETYPE_INLINE SunburstKnownLegendInlineType = "inline"
)

var allowedSunburstKnownLegendInlineTypeEnumValues = []SunburstKnownLegendInlineType{
	SUNBURSTKNOWNLEGENDINLINETYPE_INLINE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SunburstKnownLegendInlineType) GetAllowedValues() []SunburstKnownLegendInlineType {
	return allowedSunburstKnownLegendInlineTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SunburstKnownLegendInlineType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SunburstKnownLegendInlineType(value)
	return nil
}

// NewSunburstKnownLegendInlineTypeFromValue returns a pointer to a valid SunburstKnownLegendInlineType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSunburstKnownLegendInlineTypeFromValue(v string) (*SunburstKnownLegendInlineType, error) {
	ev := SunburstKnownLegendInlineType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SunburstKnownLegendInlineType: valid values are %v", v, allowedSunburstKnownLegendInlineTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SunburstKnownLegendInlineType) IsValid() bool {
	for _, existing := range allowedSunburstKnownLegendInlineTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SunburstKnownLegendInlineType value.
func (v SunburstKnownLegendInlineType) Ptr() *SunburstKnownLegendInlineType {
	return &v
}
