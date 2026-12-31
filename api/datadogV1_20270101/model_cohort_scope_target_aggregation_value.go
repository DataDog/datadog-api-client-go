// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CohortScopeTargetAggregationValue Cohort Scope Target Aggregation Value.
type CohortScopeTargetAggregationValue string

// List of CohortScopeTargetAggregationValue.
const (
	COHORTSCOPETARGETAGGREGATIONVALUE_WEIGHTED_AVG CohortScopeTargetAggregationValue = "weighted_avg"
)

var allowedCohortScopeTargetAggregationValueEnumValues = []CohortScopeTargetAggregationValue{
	COHORTSCOPETARGETAGGREGATIONVALUE_WEIGHTED_AVG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CohortScopeTargetAggregationValue) GetAllowedValues() []CohortScopeTargetAggregationValue {
	return allowedCohortScopeTargetAggregationValueEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CohortScopeTargetAggregationValue) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CohortScopeTargetAggregationValue(value)
	return nil
}

// NewCohortScopeTargetAggregationValueFromValue returns a pointer to a valid CohortScopeTargetAggregationValue
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCohortScopeTargetAggregationValueFromValue(v string) (*CohortScopeTargetAggregationValue, error) {
	ev := CohortScopeTargetAggregationValue(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CohortScopeTargetAggregationValue: valid values are %v", v, allowedCohortScopeTargetAggregationValueEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CohortScopeTargetAggregationValue) IsValid() bool {
	for _, existing := range allowedCohortScopeTargetAggregationValueEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CohortScopeTargetAggregationValue value.
func (v CohortScopeTargetAggregationValue) Ptr() *CohortScopeTargetAggregationValue {
	return &v
}
