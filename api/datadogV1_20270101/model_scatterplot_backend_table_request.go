// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScatterplotBackendTableRequest - Scatterplot Backend Table Request.
type ScatterplotBackendTableRequest struct {
	MetricRequest_20270101                                *MetricRequest
	ScatterplotBackendTableRequestFormula_20270101        *ScatterplotBackendTableRequestFormula
	ScatterplotBackendTableRequestDataProjection_20270101 *ScatterplotBackendTableRequestDataProjection

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// MetricRequest_20270101AsScatterplotBackendTableRequest is a convenience function that returns MetricRequest wrapped in ScatterplotBackendTableRequest.
func MetricRequest_20270101AsScatterplotBackendTableRequest(v *MetricRequest) ScatterplotBackendTableRequest {
	return ScatterplotBackendTableRequest{MetricRequest_20270101: v}
}

// ScatterplotBackendTableRequestFormula_20270101AsScatterplotBackendTableRequest is a convenience function that returns ScatterplotBackendTableRequestFormula wrapped in ScatterplotBackendTableRequest.
func ScatterplotBackendTableRequestFormula_20270101AsScatterplotBackendTableRequest(v *ScatterplotBackendTableRequestFormula) ScatterplotBackendTableRequest {
	return ScatterplotBackendTableRequest{ScatterplotBackendTableRequestFormula_20270101: v}
}

// ScatterplotBackendTableRequestDataProjection_20270101AsScatterplotBackendTableRequest is a convenience function that returns ScatterplotBackendTableRequestDataProjection wrapped in ScatterplotBackendTableRequest.
func ScatterplotBackendTableRequestDataProjection_20270101AsScatterplotBackendTableRequest(v *ScatterplotBackendTableRequestDataProjection) ScatterplotBackendTableRequest {
	return ScatterplotBackendTableRequest{ScatterplotBackendTableRequestDataProjection_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ScatterplotBackendTableRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into MetricRequest_20270101
	err = datadog.Unmarshal(data, &obj.MetricRequest_20270101)
	if err == nil {
		if obj.MetricRequest_20270101 != nil && obj.MetricRequest_20270101.UnparsedObject == nil {
			jsonMetricRequest_20270101, _ := datadog.Marshal(obj.MetricRequest_20270101)
			if string(jsonMetricRequest_20270101) == "{}" { // empty struct
				obj.MetricRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.MetricRequest_20270101 = nil
		}
	} else {
		obj.MetricRequest_20270101 = nil
	}

	// try to unmarshal data into ScatterplotBackendTableRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.ScatterplotBackendTableRequestFormula_20270101)
	if err == nil {
		if obj.ScatterplotBackendTableRequestFormula_20270101 != nil && obj.ScatterplotBackendTableRequestFormula_20270101.UnparsedObject == nil {
			jsonScatterplotBackendTableRequestFormula_20270101, _ := datadog.Marshal(obj.ScatterplotBackendTableRequestFormula_20270101)
			if string(jsonScatterplotBackendTableRequestFormula_20270101) == "{}" { // empty struct
				obj.ScatterplotBackendTableRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterplotBackendTableRequestFormula_20270101 = nil
		}
	} else {
		obj.ScatterplotBackendTableRequestFormula_20270101 = nil
	}

	// try to unmarshal data into ScatterplotBackendTableRequestDataProjection_20270101
	err = datadog.Unmarshal(data, &obj.ScatterplotBackendTableRequestDataProjection_20270101)
	if err == nil {
		if obj.ScatterplotBackendTableRequestDataProjection_20270101 != nil && obj.ScatterplotBackendTableRequestDataProjection_20270101.UnparsedObject == nil {
			jsonScatterplotBackendTableRequestDataProjection_20270101, _ := datadog.Marshal(obj.ScatterplotBackendTableRequestDataProjection_20270101)
			if string(jsonScatterplotBackendTableRequestDataProjection_20270101) == "{}" { // empty struct
				obj.ScatterplotBackendTableRequestDataProjection_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterplotBackendTableRequestDataProjection_20270101 = nil
		}
	} else {
		obj.ScatterplotBackendTableRequestDataProjection_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.MetricRequest_20270101 = nil
		obj.ScatterplotBackendTableRequestFormula_20270101 = nil
		obj.ScatterplotBackendTableRequestDataProjection_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ScatterplotBackendTableRequest) MarshalJSON() ([]byte, error) {
	if obj.MetricRequest_20270101 != nil {
		return datadog.Marshal(&obj.MetricRequest_20270101)
	}

	if obj.ScatterplotBackendTableRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.ScatterplotBackendTableRequestFormula_20270101)
	}

	if obj.ScatterplotBackendTableRequestDataProjection_20270101 != nil {
		return datadog.Marshal(&obj.ScatterplotBackendTableRequestDataProjection_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ScatterplotBackendTableRequest) GetActualInstance() interface{} {
	if obj.MetricRequest_20270101 != nil {
		return obj.MetricRequest_20270101
	}

	if obj.ScatterplotBackendTableRequestFormula_20270101 != nil {
		return obj.ScatterplotBackendTableRequestFormula_20270101
	}

	if obj.ScatterplotBackendTableRequestDataProjection_20270101 != nil {
		return obj.ScatterplotBackendTableRequestDataProjection_20270101
	}

	// all schemas are nil
	return nil
}
