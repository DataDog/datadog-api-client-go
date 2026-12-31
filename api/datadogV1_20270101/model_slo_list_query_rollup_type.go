// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SloListQueryRollupType Type discriminator.
type SloListQueryRollupType string

// List of SloListQueryRollupType.
const (
	SLOLISTQUERYROLLUPTYPE_DAY   SloListQueryRollupType = "day"
	SLOLISTQUERYROLLUPTYPE_WEEK  SloListQueryRollupType = "week"
	SLOLISTQUERYROLLUPTYPE_MONTH SloListQueryRollupType = "month"
)

var allowedSloListQueryRollupTypeEnumValues = []SloListQueryRollupType{
	SLOLISTQUERYROLLUPTYPE_DAY,
	SLOLISTQUERYROLLUPTYPE_WEEK,
	SLOLISTQUERYROLLUPTYPE_MONTH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SloListQueryRollupType) GetAllowedValues() []SloListQueryRollupType {
	return allowedSloListQueryRollupTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SloListQueryRollupType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SloListQueryRollupType(value)
	return nil
}

// NewSloListQueryRollupTypeFromValue returns a pointer to a valid SloListQueryRollupType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSloListQueryRollupTypeFromValue(v string) (*SloListQueryRollupType, error) {
	ev := SloListQueryRollupType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SloListQueryRollupType: valid values are %v", v, allowedSloListQueryRollupTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SloListQueryRollupType) IsValid() bool {
	for _, existing := range allowedSloListQueryRollupTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SloListQueryRollupType value.
func (v SloListQueryRollupType) Ptr() *SloListQueryRollupType {
	return &v
}
