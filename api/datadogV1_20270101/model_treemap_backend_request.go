// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TreemapBackendRequest - Treemap Backend Request.
type TreemapBackendRequest struct {
	TreemapBackendRequestFormula_20270101 *TreemapBackendRequestFormula
	TreemapBackendRequestQ_20270101       *TreemapBackendRequestQ

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TreemapBackendRequestFormula_20270101AsTreemapBackendRequest is a convenience function that returns TreemapBackendRequestFormula wrapped in TreemapBackendRequest.
func TreemapBackendRequestFormula_20270101AsTreemapBackendRequest(v *TreemapBackendRequestFormula) TreemapBackendRequest {
	return TreemapBackendRequest{TreemapBackendRequestFormula_20270101: v}
}

// TreemapBackendRequestQ_20270101AsTreemapBackendRequest is a convenience function that returns TreemapBackendRequestQ wrapped in TreemapBackendRequest.
func TreemapBackendRequestQ_20270101AsTreemapBackendRequest(v *TreemapBackendRequestQ) TreemapBackendRequest {
	return TreemapBackendRequest{TreemapBackendRequestQ_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TreemapBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TreemapBackendRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.TreemapBackendRequestFormula_20270101)
	if err == nil {
		if obj.TreemapBackendRequestFormula_20270101 != nil && obj.TreemapBackendRequestFormula_20270101.UnparsedObject == nil {
			jsonTreemapBackendRequestFormula_20270101, _ := datadog.Marshal(obj.TreemapBackendRequestFormula_20270101)
			if string(jsonTreemapBackendRequestFormula_20270101) == "{}" { // empty struct
				obj.TreemapBackendRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TreemapBackendRequestFormula_20270101 = nil
		}
	} else {
		obj.TreemapBackendRequestFormula_20270101 = nil
	}

	// try to unmarshal data into TreemapBackendRequestQ_20270101
	err = datadog.Unmarshal(data, &obj.TreemapBackendRequestQ_20270101)
	if err == nil {
		if obj.TreemapBackendRequestQ_20270101 != nil && obj.TreemapBackendRequestQ_20270101.UnparsedObject == nil {
			jsonTreemapBackendRequestQ_20270101, _ := datadog.Marshal(obj.TreemapBackendRequestQ_20270101)
			if string(jsonTreemapBackendRequestQ_20270101) == "{}" { // empty struct
				obj.TreemapBackendRequestQ_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TreemapBackendRequestQ_20270101 = nil
		}
	} else {
		obj.TreemapBackendRequestQ_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TreemapBackendRequestFormula_20270101 = nil
		obj.TreemapBackendRequestQ_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TreemapBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.TreemapBackendRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.TreemapBackendRequestFormula_20270101)
	}

	if obj.TreemapBackendRequestQ_20270101 != nil {
		return datadog.Marshal(&obj.TreemapBackendRequestQ_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TreemapBackendRequest) GetActualInstance() interface{} {
	if obj.TreemapBackendRequestFormula_20270101 != nil {
		return obj.TreemapBackendRequestFormula_20270101
	}

	if obj.TreemapBackendRequestQ_20270101 != nil {
		return obj.TreemapBackendRequestQ_20270101
	}

	// all schemas are nil
	return nil
}
