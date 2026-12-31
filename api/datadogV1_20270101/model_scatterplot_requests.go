// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScatterplotRequests - Scatterplot Requests.
type ScatterplotRequests struct {
	ScatterplotRequestsVariant1_20270101 *ScatterplotRequestsVariant1
	ScatterplotRequestsTable_20270101    *ScatterplotRequestsTable

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ScatterplotRequestsVariant1_20270101AsScatterplotRequests is a convenience function that returns ScatterplotRequestsVariant1 wrapped in ScatterplotRequests.
func ScatterplotRequestsVariant1_20270101AsScatterplotRequests(v *ScatterplotRequestsVariant1) ScatterplotRequests {
	return ScatterplotRequests{ScatterplotRequestsVariant1_20270101: v}
}

// ScatterplotRequestsTable_20270101AsScatterplotRequests is a convenience function that returns ScatterplotRequestsTable wrapped in ScatterplotRequests.
func ScatterplotRequestsTable_20270101AsScatterplotRequests(v *ScatterplotRequestsTable) ScatterplotRequests {
	return ScatterplotRequests{ScatterplotRequestsTable_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ScatterplotRequests) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ScatterplotRequestsVariant1_20270101
	err = datadog.Unmarshal(data, &obj.ScatterplotRequestsVariant1_20270101)
	if err == nil {
		if obj.ScatterplotRequestsVariant1_20270101 != nil && obj.ScatterplotRequestsVariant1_20270101.UnparsedObject == nil {
			jsonScatterplotRequestsVariant1_20270101, _ := datadog.Marshal(obj.ScatterplotRequestsVariant1_20270101)
			if string(jsonScatterplotRequestsVariant1_20270101) == "{}" { // empty struct
				obj.ScatterplotRequestsVariant1_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterplotRequestsVariant1_20270101 = nil
		}
	} else {
		obj.ScatterplotRequestsVariant1_20270101 = nil
	}

	// try to unmarshal data into ScatterplotRequestsTable_20270101
	err = datadog.Unmarshal(data, &obj.ScatterplotRequestsTable_20270101)
	if err == nil {
		if obj.ScatterplotRequestsTable_20270101 != nil && obj.ScatterplotRequestsTable_20270101.UnparsedObject == nil {
			jsonScatterplotRequestsTable_20270101, _ := datadog.Marshal(obj.ScatterplotRequestsTable_20270101)
			if string(jsonScatterplotRequestsTable_20270101) == "{}" { // empty struct
				obj.ScatterplotRequestsTable_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterplotRequestsTable_20270101 = nil
		}
	} else {
		obj.ScatterplotRequestsTable_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ScatterplotRequestsVariant1_20270101 = nil
		obj.ScatterplotRequestsTable_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ScatterplotRequests) MarshalJSON() ([]byte, error) {
	if obj.ScatterplotRequestsVariant1_20270101 != nil {
		return datadog.Marshal(&obj.ScatterplotRequestsVariant1_20270101)
	}

	if obj.ScatterplotRequestsTable_20270101 != nil {
		return datadog.Marshal(&obj.ScatterplotRequestsTable_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ScatterplotRequests) GetActualInstance() interface{} {
	if obj.ScatterplotRequestsVariant1_20270101 != nil {
		return obj.ScatterplotRequestsVariant1_20270101
	}

	if obj.ScatterplotRequestsTable_20270101 != nil {
		return obj.ScatterplotRequestsTable_20270101
	}

	// all schemas are nil
	return nil
}
