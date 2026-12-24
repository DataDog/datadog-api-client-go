// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumSankeyQuery - Rum Sankey Query.
type RumSankeyQuery struct {
	RumSourceSankeyQuery_20270101 *RumSourceSankeyQuery
	RumTargetSankeyQuery_20270101 *RumTargetSankeyQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// RumSourceSankeyQuery_20270101AsRumSankeyQuery is a convenience function that returns RumSourceSankeyQuery wrapped in RumSankeyQuery.
func RumSourceSankeyQuery_20270101AsRumSankeyQuery(v *RumSourceSankeyQuery) RumSankeyQuery {
	return RumSankeyQuery{RumSourceSankeyQuery_20270101: v}
}

// RumTargetSankeyQuery_20270101AsRumSankeyQuery is a convenience function that returns RumTargetSankeyQuery wrapped in RumSankeyQuery.
func RumTargetSankeyQuery_20270101AsRumSankeyQuery(v *RumTargetSankeyQuery) RumSankeyQuery {
	return RumSankeyQuery{RumTargetSankeyQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *RumSankeyQuery) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into RumSourceSankeyQuery_20270101
	err = datadog.Unmarshal(data, &obj.RumSourceSankeyQuery_20270101)
	if err == nil {
		if obj.RumSourceSankeyQuery_20270101 != nil && obj.RumSourceSankeyQuery_20270101.UnparsedObject == nil {
			jsonRumSourceSankeyQuery_20270101, _ := datadog.Marshal(obj.RumSourceSankeyQuery_20270101)
			if string(jsonRumSourceSankeyQuery_20270101) == "{}" { // empty struct
				obj.RumSourceSankeyQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RumSourceSankeyQuery_20270101 = nil
		}
	} else {
		obj.RumSourceSankeyQuery_20270101 = nil
	}

	// try to unmarshal data into RumTargetSankeyQuery_20270101
	err = datadog.Unmarshal(data, &obj.RumTargetSankeyQuery_20270101)
	if err == nil {
		if obj.RumTargetSankeyQuery_20270101 != nil && obj.RumTargetSankeyQuery_20270101.UnparsedObject == nil {
			jsonRumTargetSankeyQuery_20270101, _ := datadog.Marshal(obj.RumTargetSankeyQuery_20270101)
			if string(jsonRumTargetSankeyQuery_20270101) == "{}" { // empty struct
				obj.RumTargetSankeyQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RumTargetSankeyQuery_20270101 = nil
		}
	} else {
		obj.RumTargetSankeyQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.RumSourceSankeyQuery_20270101 = nil
		obj.RumTargetSankeyQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj RumSankeyQuery) MarshalJSON() ([]byte, error) {
	if obj.RumSourceSankeyQuery_20270101 != nil {
		return datadog.Marshal(&obj.RumSourceSankeyQuery_20270101)
	}

	if obj.RumTargetSankeyQuery_20270101 != nil {
		return datadog.Marshal(&obj.RumTargetSankeyQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *RumSankeyQuery) GetActualInstance() interface{} {
	if obj.RumSourceSankeyQuery_20270101 != nil {
		return obj.RumSourceSankeyQuery_20270101
	}

	if obj.RumTargetSankeyQuery_20270101 != nil {
		return obj.RumTargetSankeyQuery_20270101
	}

	// all schemas are nil
	return nil
}
