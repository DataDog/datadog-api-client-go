// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ChangeBackendRequest - Change Backend Request.
type ChangeBackendRequest struct {
	ChangeBackendRequestFormula_20270101 *ChangeBackendRequestFormula
	ChangeBackendRequestQ_20270101       *ChangeBackendRequestQ

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ChangeBackendRequestFormula_20270101AsChangeBackendRequest is a convenience function that returns ChangeBackendRequestFormula wrapped in ChangeBackendRequest.
func ChangeBackendRequestFormula_20270101AsChangeBackendRequest(v *ChangeBackendRequestFormula) ChangeBackendRequest {
	return ChangeBackendRequest{ChangeBackendRequestFormula_20270101: v}
}

// ChangeBackendRequestQ_20270101AsChangeBackendRequest is a convenience function that returns ChangeBackendRequestQ wrapped in ChangeBackendRequest.
func ChangeBackendRequestQ_20270101AsChangeBackendRequest(v *ChangeBackendRequestQ) ChangeBackendRequest {
	return ChangeBackendRequest{ChangeBackendRequestQ_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ChangeBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ChangeBackendRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.ChangeBackendRequestFormula_20270101)
	if err == nil {
		if obj.ChangeBackendRequestFormula_20270101 != nil && obj.ChangeBackendRequestFormula_20270101.UnparsedObject == nil {
			jsonChangeBackendRequestFormula_20270101, _ := datadog.Marshal(obj.ChangeBackendRequestFormula_20270101)
			if string(jsonChangeBackendRequestFormula_20270101) == "{}" { // empty struct
				obj.ChangeBackendRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ChangeBackendRequestFormula_20270101 = nil
		}
	} else {
		obj.ChangeBackendRequestFormula_20270101 = nil
	}

	// try to unmarshal data into ChangeBackendRequestQ_20270101
	err = datadog.Unmarshal(data, &obj.ChangeBackendRequestQ_20270101)
	if err == nil {
		if obj.ChangeBackendRequestQ_20270101 != nil && obj.ChangeBackendRequestQ_20270101.UnparsedObject == nil {
			jsonChangeBackendRequestQ_20270101, _ := datadog.Marshal(obj.ChangeBackendRequestQ_20270101)
			if string(jsonChangeBackendRequestQ_20270101) == "{}" { // empty struct
				obj.ChangeBackendRequestQ_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ChangeBackendRequestQ_20270101 = nil
		}
	} else {
		obj.ChangeBackendRequestQ_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ChangeBackendRequestFormula_20270101 = nil
		obj.ChangeBackendRequestQ_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ChangeBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.ChangeBackendRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.ChangeBackendRequestFormula_20270101)
	}

	if obj.ChangeBackendRequestQ_20270101 != nil {
		return datadog.Marshal(&obj.ChangeBackendRequestQ_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ChangeBackendRequest) GetActualInstance() interface{} {
	if obj.ChangeBackendRequestFormula_20270101 != nil {
		return obj.ChangeBackendRequestFormula_20270101
	}

	if obj.ChangeBackendRequestQ_20270101 != nil {
		return obj.ChangeBackendRequestQ_20270101
	}

	// all schemas are nil
	return nil
}
