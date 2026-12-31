// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BarChartBackendRequest - Bar Chart Backend Request.
type BarChartBackendRequest struct {
	FormattedScalarFormulaRequest_20270101 *FormattedScalarFormulaRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FormattedScalarFormulaRequest_20270101AsBarChartBackendRequest is a convenience function that returns FormattedScalarFormulaRequest wrapped in BarChartBackendRequest.
func FormattedScalarFormulaRequest_20270101AsBarChartBackendRequest(v *FormattedScalarFormulaRequest) BarChartBackendRequest {
	return BarChartBackendRequest{FormattedScalarFormulaRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *BarChartBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FormattedScalarFormulaRequest_20270101
	err = datadog.Unmarshal(data, &obj.FormattedScalarFormulaRequest_20270101)
	if err == nil {
		if obj.FormattedScalarFormulaRequest_20270101 != nil && obj.FormattedScalarFormulaRequest_20270101.UnparsedObject == nil {
			jsonFormattedScalarFormulaRequest_20270101, _ := datadog.Marshal(obj.FormattedScalarFormulaRequest_20270101)
			if string(jsonFormattedScalarFormulaRequest_20270101) == "{}" { // empty struct
				obj.FormattedScalarFormulaRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FormattedScalarFormulaRequest_20270101 = nil
		}
	} else {
		obj.FormattedScalarFormulaRequest_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FormattedScalarFormulaRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj BarChartBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.FormattedScalarFormulaRequest_20270101 != nil {
		return datadog.Marshal(&obj.FormattedScalarFormulaRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *BarChartBackendRequest) GetActualInstance() interface{} {
	if obj.FormattedScalarFormulaRequest_20270101 != nil {
		return obj.FormattedScalarFormulaRequest_20270101
	}

	// all schemas are nil
	return nil
}
