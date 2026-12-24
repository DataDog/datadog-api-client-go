// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapBackendPointsRequest - Geomap Backend Points Request.
type GeomapBackendPointsRequest struct {
	GeomapBackendPointsRequestVariant1_20270101             *GeomapBackendPointsRequestVariant1
	GeomapBackendPointsRequestVariant2_20270101             *GeomapBackendPointsRequestVariant2
	GeomapBackendPointsRequestVariant3_20270101             *GeomapBackendPointsRequestVariant3
	GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 *GeomapBackendPointsRequestNetworkDevicesGeomap
	GeomapBackendPointsRequestDataProjection_20270101       *GeomapBackendPointsRequestDataProjection

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// GeomapBackendPointsRequestVariant1_20270101AsGeomapBackendPointsRequest is a convenience function that returns GeomapBackendPointsRequestVariant1 wrapped in GeomapBackendPointsRequest.
func GeomapBackendPointsRequestVariant1_20270101AsGeomapBackendPointsRequest(v *GeomapBackendPointsRequestVariant1) GeomapBackendPointsRequest {
	return GeomapBackendPointsRequest{GeomapBackendPointsRequestVariant1_20270101: v}
}

// GeomapBackendPointsRequestVariant2_20270101AsGeomapBackendPointsRequest is a convenience function that returns GeomapBackendPointsRequestVariant2 wrapped in GeomapBackendPointsRequest.
func GeomapBackendPointsRequestVariant2_20270101AsGeomapBackendPointsRequest(v *GeomapBackendPointsRequestVariant2) GeomapBackendPointsRequest {
	return GeomapBackendPointsRequest{GeomapBackendPointsRequestVariant2_20270101: v}
}

// GeomapBackendPointsRequestVariant3_20270101AsGeomapBackendPointsRequest is a convenience function that returns GeomapBackendPointsRequestVariant3 wrapped in GeomapBackendPointsRequest.
func GeomapBackendPointsRequestVariant3_20270101AsGeomapBackendPointsRequest(v *GeomapBackendPointsRequestVariant3) GeomapBackendPointsRequest {
	return GeomapBackendPointsRequest{GeomapBackendPointsRequestVariant3_20270101: v}
}

// GeomapBackendPointsRequestNetworkDevicesGeomap_20270101AsGeomapBackendPointsRequest is a convenience function that returns GeomapBackendPointsRequestNetworkDevicesGeomap wrapped in GeomapBackendPointsRequest.
func GeomapBackendPointsRequestNetworkDevicesGeomap_20270101AsGeomapBackendPointsRequest(v *GeomapBackendPointsRequestNetworkDevicesGeomap) GeomapBackendPointsRequest {
	return GeomapBackendPointsRequest{GeomapBackendPointsRequestNetworkDevicesGeomap_20270101: v}
}

// GeomapBackendPointsRequestDataProjection_20270101AsGeomapBackendPointsRequest is a convenience function that returns GeomapBackendPointsRequestDataProjection wrapped in GeomapBackendPointsRequest.
func GeomapBackendPointsRequestDataProjection_20270101AsGeomapBackendPointsRequest(v *GeomapBackendPointsRequestDataProjection) GeomapBackendPointsRequest {
	return GeomapBackendPointsRequest{GeomapBackendPointsRequestDataProjection_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *GeomapBackendPointsRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into GeomapBackendPointsRequestVariant1_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendPointsRequestVariant1_20270101)
	if err == nil {
		if obj.GeomapBackendPointsRequestVariant1_20270101 != nil && obj.GeomapBackendPointsRequestVariant1_20270101.UnparsedObject == nil {
			jsonGeomapBackendPointsRequestVariant1_20270101, _ := datadog.Marshal(obj.GeomapBackendPointsRequestVariant1_20270101)
			if string(jsonGeomapBackendPointsRequestVariant1_20270101) == "{}" { // empty struct
				obj.GeomapBackendPointsRequestVariant1_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendPointsRequestVariant1_20270101 = nil
		}
	} else {
		obj.GeomapBackendPointsRequestVariant1_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendPointsRequestVariant2_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendPointsRequestVariant2_20270101)
	if err == nil {
		if obj.GeomapBackendPointsRequestVariant2_20270101 != nil && obj.GeomapBackendPointsRequestVariant2_20270101.UnparsedObject == nil {
			jsonGeomapBackendPointsRequestVariant2_20270101, _ := datadog.Marshal(obj.GeomapBackendPointsRequestVariant2_20270101)
			if string(jsonGeomapBackendPointsRequestVariant2_20270101) == "{}" { // empty struct
				obj.GeomapBackendPointsRequestVariant2_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendPointsRequestVariant2_20270101 = nil
		}
	} else {
		obj.GeomapBackendPointsRequestVariant2_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendPointsRequestVariant3_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendPointsRequestVariant3_20270101)
	if err == nil {
		if obj.GeomapBackendPointsRequestVariant3_20270101 != nil && obj.GeomapBackendPointsRequestVariant3_20270101.UnparsedObject == nil {
			jsonGeomapBackendPointsRequestVariant3_20270101, _ := datadog.Marshal(obj.GeomapBackendPointsRequestVariant3_20270101)
			if string(jsonGeomapBackendPointsRequestVariant3_20270101) == "{}" { // empty struct
				obj.GeomapBackendPointsRequestVariant3_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendPointsRequestVariant3_20270101 = nil
		}
	} else {
		obj.GeomapBackendPointsRequestVariant3_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendPointsRequestNetworkDevicesGeomap_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101)
	if err == nil {
		if obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 != nil && obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101.UnparsedObject == nil {
			jsonGeomapBackendPointsRequestNetworkDevicesGeomap_20270101, _ := datadog.Marshal(obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101)
			if string(jsonGeomapBackendPointsRequestNetworkDevicesGeomap_20270101) == "{}" { // empty struct
				obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 = nil
		}
	} else {
		obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendPointsRequestDataProjection_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendPointsRequestDataProjection_20270101)
	if err == nil {
		if obj.GeomapBackendPointsRequestDataProjection_20270101 != nil && obj.GeomapBackendPointsRequestDataProjection_20270101.UnparsedObject == nil {
			jsonGeomapBackendPointsRequestDataProjection_20270101, _ := datadog.Marshal(obj.GeomapBackendPointsRequestDataProjection_20270101)
			if string(jsonGeomapBackendPointsRequestDataProjection_20270101) == "{}" { // empty struct
				obj.GeomapBackendPointsRequestDataProjection_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendPointsRequestDataProjection_20270101 = nil
		}
	} else {
		obj.GeomapBackendPointsRequestDataProjection_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.GeomapBackendPointsRequestVariant1_20270101 = nil
		obj.GeomapBackendPointsRequestVariant2_20270101 = nil
		obj.GeomapBackendPointsRequestVariant3_20270101 = nil
		obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 = nil
		obj.GeomapBackendPointsRequestDataProjection_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj GeomapBackendPointsRequest) MarshalJSON() ([]byte, error) {
	if obj.GeomapBackendPointsRequestVariant1_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendPointsRequestVariant1_20270101)
	}

	if obj.GeomapBackendPointsRequestVariant2_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendPointsRequestVariant2_20270101)
	}

	if obj.GeomapBackendPointsRequestVariant3_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendPointsRequestVariant3_20270101)
	}

	if obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101)
	}

	if obj.GeomapBackendPointsRequestDataProjection_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendPointsRequestDataProjection_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *GeomapBackendPointsRequest) GetActualInstance() interface{} {
	if obj.GeomapBackendPointsRequestVariant1_20270101 != nil {
		return obj.GeomapBackendPointsRequestVariant1_20270101
	}

	if obj.GeomapBackendPointsRequestVariant2_20270101 != nil {
		return obj.GeomapBackendPointsRequestVariant2_20270101
	}

	if obj.GeomapBackendPointsRequestVariant3_20270101 != nil {
		return obj.GeomapBackendPointsRequestVariant3_20270101
	}

	if obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101 != nil {
		return obj.GeomapBackendPointsRequestNetworkDevicesGeomap_20270101
	}

	if obj.GeomapBackendPointsRequestDataProjection_20270101 != nil {
		return obj.GeomapBackendPointsRequestDataProjection_20270101
	}

	// all schemas are nil
	return nil
}
