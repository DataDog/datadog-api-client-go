// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CohortQuery - Cohort Query.
type CohortQuery struct {
	RumCohortQuery_20270101              *RumCohortQuery
	ProductAnalyticsCohortQuery_20270101 *ProductAnalyticsCohortQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// RumCohortQuery_20270101AsCohortQuery is a convenience function that returns RumCohortQuery wrapped in CohortQuery.
func RumCohortQuery_20270101AsCohortQuery(v *RumCohortQuery) CohortQuery {
	return CohortQuery{RumCohortQuery_20270101: v}
}

// ProductAnalyticsCohortQuery_20270101AsCohortQuery is a convenience function that returns ProductAnalyticsCohortQuery wrapped in CohortQuery.
func ProductAnalyticsCohortQuery_20270101AsCohortQuery(v *ProductAnalyticsCohortQuery) CohortQuery {
	return CohortQuery{ProductAnalyticsCohortQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *CohortQuery) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into RumCohortQuery_20270101
	err = datadog.Unmarshal(data, &obj.RumCohortQuery_20270101)
	if err == nil {
		if obj.RumCohortQuery_20270101 != nil && obj.RumCohortQuery_20270101.UnparsedObject == nil {
			jsonRumCohortQuery_20270101, _ := datadog.Marshal(obj.RumCohortQuery_20270101)
			if string(jsonRumCohortQuery_20270101) == "{}" { // empty struct
				obj.RumCohortQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RumCohortQuery_20270101 = nil
		}
	} else {
		obj.RumCohortQuery_20270101 = nil
	}

	// try to unmarshal data into ProductAnalyticsCohortQuery_20270101
	err = datadog.Unmarshal(data, &obj.ProductAnalyticsCohortQuery_20270101)
	if err == nil {
		if obj.ProductAnalyticsCohortQuery_20270101 != nil && obj.ProductAnalyticsCohortQuery_20270101.UnparsedObject == nil {
			jsonProductAnalyticsCohortQuery_20270101, _ := datadog.Marshal(obj.ProductAnalyticsCohortQuery_20270101)
			if string(jsonProductAnalyticsCohortQuery_20270101) == "{}" { // empty struct
				obj.ProductAnalyticsCohortQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ProductAnalyticsCohortQuery_20270101 = nil
		}
	} else {
		obj.ProductAnalyticsCohortQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.RumCohortQuery_20270101 = nil
		obj.ProductAnalyticsCohortQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj CohortQuery) MarshalJSON() ([]byte, error) {
	if obj.RumCohortQuery_20270101 != nil {
		return datadog.Marshal(&obj.RumCohortQuery_20270101)
	}

	if obj.ProductAnalyticsCohortQuery_20270101 != nil {
		return datadog.Marshal(&obj.ProductAnalyticsCohortQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *CohortQuery) GetActualInstance() interface{} {
	if obj.RumCohortQuery_20270101 != nil {
		return obj.RumCohortQuery_20270101
	}

	if obj.ProductAnalyticsCohortQuery_20270101 != nil {
		return obj.ProductAnalyticsCohortQuery_20270101
	}

	// all schemas are nil
	return nil
}
