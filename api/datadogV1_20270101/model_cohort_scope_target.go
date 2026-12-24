// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CohortScopeTarget - Cohort Scope Target.
type CohortScopeTarget struct {
	CohortScopeTargetIndex_20270101       *CohortScopeTargetIndex
	CohortScopeTargetAggregation_20270101 *CohortScopeTargetAggregation

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// CohortScopeTargetIndex_20270101AsCohortScopeTarget is a convenience function that returns CohortScopeTargetIndex wrapped in CohortScopeTarget.
func CohortScopeTargetIndex_20270101AsCohortScopeTarget(v *CohortScopeTargetIndex) CohortScopeTarget {
	return CohortScopeTarget{CohortScopeTargetIndex_20270101: v}
}

// CohortScopeTargetAggregation_20270101AsCohortScopeTarget is a convenience function that returns CohortScopeTargetAggregation wrapped in CohortScopeTarget.
func CohortScopeTargetAggregation_20270101AsCohortScopeTarget(v *CohortScopeTargetAggregation) CohortScopeTarget {
	return CohortScopeTarget{CohortScopeTargetAggregation_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *CohortScopeTarget) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into CohortScopeTargetIndex_20270101
	err = datadog.Unmarshal(data, &obj.CohortScopeTargetIndex_20270101)
	if err == nil {
		if obj.CohortScopeTargetIndex_20270101 != nil && obj.CohortScopeTargetIndex_20270101.UnparsedObject == nil {
			jsonCohortScopeTargetIndex_20270101, _ := datadog.Marshal(obj.CohortScopeTargetIndex_20270101)
			if string(jsonCohortScopeTargetIndex_20270101) == "{}" { // empty struct
				obj.CohortScopeTargetIndex_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CohortScopeTargetIndex_20270101 = nil
		}
	} else {
		obj.CohortScopeTargetIndex_20270101 = nil
	}

	// try to unmarshal data into CohortScopeTargetAggregation_20270101
	err = datadog.Unmarshal(data, &obj.CohortScopeTargetAggregation_20270101)
	if err == nil {
		if obj.CohortScopeTargetAggregation_20270101 != nil && obj.CohortScopeTargetAggregation_20270101.UnparsedObject == nil {
			jsonCohortScopeTargetAggregation_20270101, _ := datadog.Marshal(obj.CohortScopeTargetAggregation_20270101)
			if string(jsonCohortScopeTargetAggregation_20270101) == "{}" { // empty struct
				obj.CohortScopeTargetAggregation_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CohortScopeTargetAggregation_20270101 = nil
		}
	} else {
		obj.CohortScopeTargetAggregation_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.CohortScopeTargetIndex_20270101 = nil
		obj.CohortScopeTargetAggregation_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj CohortScopeTarget) MarshalJSON() ([]byte, error) {
	if obj.CohortScopeTargetIndex_20270101 != nil {
		return datadog.Marshal(&obj.CohortScopeTargetIndex_20270101)
	}

	if obj.CohortScopeTargetAggregation_20270101 != nil {
		return datadog.Marshal(&obj.CohortScopeTargetAggregation_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *CohortScopeTarget) GetActualInstance() interface{} {
	if obj.CohortScopeTargetIndex_20270101 != nil {
		return obj.CohortScopeTargetIndex_20270101
	}

	if obj.CohortScopeTargetAggregation_20270101 != nil {
		return obj.CohortScopeTargetAggregation_20270101
	}

	// all schemas are nil
	return nil
}
