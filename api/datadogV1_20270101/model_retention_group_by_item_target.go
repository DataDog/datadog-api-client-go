// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RetentionGroupByItemTarget Retention Group By Item Target.
type RetentionGroupByItemTarget string

// List of RetentionGroupByItemTarget.
const (
	RETENTIONGROUPBYITEMTARGET_COHORT        RetentionGroupByItemTarget = "cohort"
	RETENTIONGROUPBYITEMTARGET_RETURN_PERIOD RetentionGroupByItemTarget = "return_period"
)

var allowedRetentionGroupByItemTargetEnumValues = []RetentionGroupByItemTarget{
	RETENTIONGROUPBYITEMTARGET_COHORT,
	RETENTIONGROUPBYITEMTARGET_RETURN_PERIOD,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RetentionGroupByItemTarget) GetAllowedValues() []RetentionGroupByItemTarget {
	return allowedRetentionGroupByItemTargetEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RetentionGroupByItemTarget) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RetentionGroupByItemTarget(value)
	return nil
}

// NewRetentionGroupByItemTargetFromValue returns a pointer to a valid RetentionGroupByItemTarget
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRetentionGroupByItemTargetFromValue(v string) (*RetentionGroupByItemTarget, error) {
	ev := RetentionGroupByItemTarget(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RetentionGroupByItemTarget: valid values are %v", v, allowedRetentionGroupByItemTargetEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RetentionGroupByItemTarget) IsValid() bool {
	for _, existing := range allowedRetentionGroupByItemTargetEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RetentionGroupByItemTarget value.
func (v RetentionGroupByItemTarget) Ptr() *RetentionGroupByItemTarget {
	return &v
}
