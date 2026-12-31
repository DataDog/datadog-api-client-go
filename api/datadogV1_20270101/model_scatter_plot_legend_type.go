// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScatterPlotLegendType - Scatter Plot Legend Type.
type ScatterPlotLegendType struct {
	ScatterPlotLegendTypeAutomatic_20270101 *ScatterPlotLegendTypeAutomatic
	SunburstKnownLegendNone_20270101        *SunburstKnownLegendNone

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ScatterPlotLegendTypeAutomatic_20270101AsScatterPlotLegendType is a convenience function that returns ScatterPlotLegendTypeAutomatic wrapped in ScatterPlotLegendType.
func ScatterPlotLegendTypeAutomatic_20270101AsScatterPlotLegendType(v *ScatterPlotLegendTypeAutomatic) ScatterPlotLegendType {
	return ScatterPlotLegendType{ScatterPlotLegendTypeAutomatic_20270101: v}
}

// SunburstKnownLegendNone_20270101AsScatterPlotLegendType is a convenience function that returns SunburstKnownLegendNone wrapped in ScatterPlotLegendType.
func SunburstKnownLegendNone_20270101AsScatterPlotLegendType(v *SunburstKnownLegendNone) ScatterPlotLegendType {
	return ScatterPlotLegendType{SunburstKnownLegendNone_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ScatterPlotLegendType) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ScatterPlotLegendTypeAutomatic_20270101
	err = datadog.Unmarshal(data, &obj.ScatterPlotLegendTypeAutomatic_20270101)
	if err == nil {
		if obj.ScatterPlotLegendTypeAutomatic_20270101 != nil && obj.ScatterPlotLegendTypeAutomatic_20270101.UnparsedObject == nil {
			jsonScatterPlotLegendTypeAutomatic_20270101, _ := datadog.Marshal(obj.ScatterPlotLegendTypeAutomatic_20270101)
			if string(jsonScatterPlotLegendTypeAutomatic_20270101) == "{}" { // empty struct
				obj.ScatterPlotLegendTypeAutomatic_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterPlotLegendTypeAutomatic_20270101 = nil
		}
	} else {
		obj.ScatterPlotLegendTypeAutomatic_20270101 = nil
	}

	// try to unmarshal data into SunburstKnownLegendNone_20270101
	err = datadog.Unmarshal(data, &obj.SunburstKnownLegendNone_20270101)
	if err == nil {
		if obj.SunburstKnownLegendNone_20270101 != nil && obj.SunburstKnownLegendNone_20270101.UnparsedObject == nil {
			jsonSunburstKnownLegendNone_20270101, _ := datadog.Marshal(obj.SunburstKnownLegendNone_20270101)
			if string(jsonSunburstKnownLegendNone_20270101) == "{}" { // empty struct
				obj.SunburstKnownLegendNone_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SunburstKnownLegendNone_20270101 = nil
		}
	} else {
		obj.SunburstKnownLegendNone_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ScatterPlotLegendTypeAutomatic_20270101 = nil
		obj.SunburstKnownLegendNone_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ScatterPlotLegendType) MarshalJSON() ([]byte, error) {
	if obj.ScatterPlotLegendTypeAutomatic_20270101 != nil {
		return datadog.Marshal(&obj.ScatterPlotLegendTypeAutomatic_20270101)
	}

	if obj.SunburstKnownLegendNone_20270101 != nil {
		return datadog.Marshal(&obj.SunburstKnownLegendNone_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ScatterPlotLegendType) GetActualInstance() interface{} {
	if obj.ScatterPlotLegendTypeAutomatic_20270101 != nil {
		return obj.ScatterPlotLegendTypeAutomatic_20270101
	}

	if obj.SunburstKnownLegendNone_20270101 != nil {
		return obj.SunburstKnownLegendNone_20270101
	}

	// all schemas are nil
	return nil
}
