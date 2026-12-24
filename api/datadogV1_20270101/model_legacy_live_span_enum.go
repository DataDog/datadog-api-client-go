// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyLiveSpanEnum Legacy Live Span Enum.
type LegacyLiveSpanEnum string

// List of LegacyLiveSpanEnum.
const (
	LEGACYLIVESPANENUM_GLOBAL        LegacyLiveSpanEnum = "global"
	LEGACYLIVESPANENUM_ALERT         LegacyLiveSpanEnum = "alert"
	LEGACYLIVESPANENUM_FULL_WEEK     LegacyLiveSpanEnum = "full_week"
	LEGACYLIVESPANENUM_FULL_MONTH    LegacyLiveSpanEnum = "full_month"
	LEGACYLIVESPANENUM_WEEK_TO_DATE  LegacyLiveSpanEnum = "week_to_date"
	LEGACYLIVESPANENUM_MONTH_TO_DATE LegacyLiveSpanEnum = "month_to_date"
	LEGACYLIVESPANENUM_YEAR_TO_DATE  LegacyLiveSpanEnum = "year_to_date"
)

var allowedLegacyLiveSpanEnumEnumValues = []LegacyLiveSpanEnum{
	LEGACYLIVESPANENUM_GLOBAL,
	LEGACYLIVESPANENUM_ALERT,
	LEGACYLIVESPANENUM_FULL_WEEK,
	LEGACYLIVESPANENUM_FULL_MONTH,
	LEGACYLIVESPANENUM_WEEK_TO_DATE,
	LEGACYLIVESPANENUM_MONTH_TO_DATE,
	LEGACYLIVESPANENUM_YEAR_TO_DATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LegacyLiveSpanEnum) GetAllowedValues() []LegacyLiveSpanEnum {
	return allowedLegacyLiveSpanEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LegacyLiveSpanEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LegacyLiveSpanEnum(value)
	return nil
}

// NewLegacyLiveSpanEnumFromValue returns a pointer to a valid LegacyLiveSpanEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLegacyLiveSpanEnumFromValue(v string) (*LegacyLiveSpanEnum, error) {
	ev := LegacyLiveSpanEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LegacyLiveSpanEnum: valid values are %v", v, allowedLegacyLiveSpanEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LegacyLiveSpanEnum) IsValid() bool {
	for _, existing := range allowedLegacyLiveSpanEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LegacyLiveSpanEnum value.
func (v LegacyLiveSpanEnum) Ptr() *LegacyLiveSpanEnum {
	return &v
}
