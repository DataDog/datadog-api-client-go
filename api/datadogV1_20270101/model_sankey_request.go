// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SankeyRequest - Sankey Request.
type SankeyRequest struct {
	NetworkSankeyRequest_20270101 *NetworkSankeyRequest
	RumSankeyRequest_20270101     *RumSankeyRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// NetworkSankeyRequest_20270101AsSankeyRequest is a convenience function that returns NetworkSankeyRequest wrapped in SankeyRequest.
func NetworkSankeyRequest_20270101AsSankeyRequest(v *NetworkSankeyRequest) SankeyRequest {
	return SankeyRequest{NetworkSankeyRequest_20270101: v}
}

// RumSankeyRequest_20270101AsSankeyRequest is a convenience function that returns RumSankeyRequest wrapped in SankeyRequest.
func RumSankeyRequest_20270101AsSankeyRequest(v *RumSankeyRequest) SankeyRequest {
	return SankeyRequest{RumSankeyRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *SankeyRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into NetworkSankeyRequest_20270101
	err = datadog.Unmarshal(data, &obj.NetworkSankeyRequest_20270101)
	if err == nil {
		if obj.NetworkSankeyRequest_20270101 != nil && obj.NetworkSankeyRequest_20270101.UnparsedObject == nil {
			jsonNetworkSankeyRequest_20270101, _ := datadog.Marshal(obj.NetworkSankeyRequest_20270101)
			if string(jsonNetworkSankeyRequest_20270101) == "{}" { // empty struct
				obj.NetworkSankeyRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.NetworkSankeyRequest_20270101 = nil
		}
	} else {
		obj.NetworkSankeyRequest_20270101 = nil
	}

	// try to unmarshal data into RumSankeyRequest_20270101
	err = datadog.Unmarshal(data, &obj.RumSankeyRequest_20270101)
	if err == nil {
		if obj.RumSankeyRequest_20270101 != nil && obj.RumSankeyRequest_20270101.UnparsedObject == nil {
			jsonRumSankeyRequest_20270101, _ := datadog.Marshal(obj.RumSankeyRequest_20270101)
			if string(jsonRumSankeyRequest_20270101) == "{}" { // empty struct
				obj.RumSankeyRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RumSankeyRequest_20270101 = nil
		}
	} else {
		obj.RumSankeyRequest_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.NetworkSankeyRequest_20270101 = nil
		obj.RumSankeyRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj SankeyRequest) MarshalJSON() ([]byte, error) {
	if obj.NetworkSankeyRequest_20270101 != nil {
		return datadog.Marshal(&obj.NetworkSankeyRequest_20270101)
	}

	if obj.RumSankeyRequest_20270101 != nil {
		return datadog.Marshal(&obj.RumSankeyRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *SankeyRequest) GetActualInstance() interface{} {
	if obj.NetworkSankeyRequest_20270101 != nil {
		return obj.NetworkSankeyRequest_20270101
	}

	if obj.RumSankeyRequest_20270101 != nil {
		return obj.RumSankeyRequest_20270101
	}

	// all schemas are nil
	return nil
}
