// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SloMeasureEnum Slo Measure Enum.
type SloMeasureEnum string

// List of SloMeasureEnum.
const (
	SLOMEASUREENUM_BURN_RATE              SloMeasureEnum = "burn_rate"
	SLOMEASUREENUM_ERROR_BUDGET_BURNDOWN  SloMeasureEnum = "error_budget_burndown"
	SLOMEASUREENUM_ERROR_BUDGET_REMAINING SloMeasureEnum = "error_budget_remaining"
	SLOMEASUREENUM_SLO_STATUS             SloMeasureEnum = "slo_status"
)

var allowedSloMeasureEnumEnumValues = []SloMeasureEnum{
	SLOMEASUREENUM_BURN_RATE,
	SLOMEASUREENUM_ERROR_BUDGET_BURNDOWN,
	SLOMEASUREENUM_ERROR_BUDGET_REMAINING,
	SLOMEASUREENUM_SLO_STATUS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SloMeasureEnum) GetAllowedValues() []SloMeasureEnum {
	return allowedSloMeasureEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SloMeasureEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SloMeasureEnum(value)
	return nil
}

// NewSloMeasureEnumFromValue returns a pointer to a valid SloMeasureEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSloMeasureEnumFromValue(v string) (*SloMeasureEnum, error) {
	ev := SloMeasureEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SloMeasureEnum: valid values are %v", v, allowedSloMeasureEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SloMeasureEnum) IsValid() bool {
	for _, existing := range allowedSloMeasureEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SloMeasureEnum value.
func (v SloMeasureEnum) Ptr() *SloMeasureEnum {
	return &v
}
