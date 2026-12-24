// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CellScopeCohortTarget - Cell Scope Cohort Target.
type CellScopeCohortTarget struct {
	CellScopeCohortTargetIndex_20270101       *CellScopeCohortTargetIndex
	CellScopeCohortTargetAggregation_20270101 *CellScopeCohortTargetAggregation

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// CellScopeCohortTargetIndex_20270101AsCellScopeCohortTarget is a convenience function that returns CellScopeCohortTargetIndex wrapped in CellScopeCohortTarget.
func CellScopeCohortTargetIndex_20270101AsCellScopeCohortTarget(v *CellScopeCohortTargetIndex) CellScopeCohortTarget {
	return CellScopeCohortTarget{CellScopeCohortTargetIndex_20270101: v}
}

// CellScopeCohortTargetAggregation_20270101AsCellScopeCohortTarget is a convenience function that returns CellScopeCohortTargetAggregation wrapped in CellScopeCohortTarget.
func CellScopeCohortTargetAggregation_20270101AsCellScopeCohortTarget(v *CellScopeCohortTargetAggregation) CellScopeCohortTarget {
	return CellScopeCohortTarget{CellScopeCohortTargetAggregation_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *CellScopeCohortTarget) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into CellScopeCohortTargetIndex_20270101
	err = datadog.Unmarshal(data, &obj.CellScopeCohortTargetIndex_20270101)
	if err == nil {
		if obj.CellScopeCohortTargetIndex_20270101 != nil && obj.CellScopeCohortTargetIndex_20270101.UnparsedObject == nil {
			jsonCellScopeCohortTargetIndex_20270101, _ := datadog.Marshal(obj.CellScopeCohortTargetIndex_20270101)
			if string(jsonCellScopeCohortTargetIndex_20270101) == "{}" { // empty struct
				obj.CellScopeCohortTargetIndex_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CellScopeCohortTargetIndex_20270101 = nil
		}
	} else {
		obj.CellScopeCohortTargetIndex_20270101 = nil
	}

	// try to unmarshal data into CellScopeCohortTargetAggregation_20270101
	err = datadog.Unmarshal(data, &obj.CellScopeCohortTargetAggregation_20270101)
	if err == nil {
		if obj.CellScopeCohortTargetAggregation_20270101 != nil && obj.CellScopeCohortTargetAggregation_20270101.UnparsedObject == nil {
			jsonCellScopeCohortTargetAggregation_20270101, _ := datadog.Marshal(obj.CellScopeCohortTargetAggregation_20270101)
			if string(jsonCellScopeCohortTargetAggregation_20270101) == "{}" { // empty struct
				obj.CellScopeCohortTargetAggregation_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CellScopeCohortTargetAggregation_20270101 = nil
		}
	} else {
		obj.CellScopeCohortTargetAggregation_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.CellScopeCohortTargetIndex_20270101 = nil
		obj.CellScopeCohortTargetAggregation_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj CellScopeCohortTarget) MarshalJSON() ([]byte, error) {
	if obj.CellScopeCohortTargetIndex_20270101 != nil {
		return datadog.Marshal(&obj.CellScopeCohortTargetIndex_20270101)
	}

	if obj.CellScopeCohortTargetAggregation_20270101 != nil {
		return datadog.Marshal(&obj.CellScopeCohortTargetAggregation_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *CellScopeCohortTarget) GetActualInstance() interface{} {
	if obj.CellScopeCohortTargetIndex_20270101 != nil {
		return obj.CellScopeCohortTargetIndex_20270101
	}

	if obj.CellScopeCohortTargetAggregation_20270101 != nil {
		return obj.CellScopeCohortTargetAggregation_20270101
	}

	// all schemas are nil
	return nil
}
