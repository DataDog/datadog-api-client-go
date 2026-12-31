// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridColor - A color string, or two color strings for the light and dark themes, in that order.
type HeatgridColor struct {
	String                     *string
	HeatgridColorPair_20270101 *[]string

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// StringAsHeatgridColor is a convenience function that returns string wrapped in HeatgridColor.
func StringAsHeatgridColor(v *string) HeatgridColor {
	return HeatgridColor{String: v}
}

// HeatgridColorPair_20270101AsHeatgridColor is a convenience function that returns []string wrapped in HeatgridColor.
func HeatgridColorPair_20270101AsHeatgridColor(v *[]string) HeatgridColor {
	return HeatgridColor{HeatgridColorPair_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *HeatgridColor) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into String
	err = datadog.Unmarshal(data, &obj.String)
	if err == nil {
		if obj.String != nil {
			jsonString, _ := datadog.Marshal(obj.String)
			if string(jsonString) == "{}" { // empty struct
				obj.String = nil
			} else {
				match++
			}
		} else {
			obj.String = nil
		}
	} else {
		obj.String = nil
	}

	// try to unmarshal data into HeatgridColorPair_20270101
	err = datadog.Unmarshal(data, &obj.HeatgridColorPair_20270101)
	if err == nil {
		if obj.HeatgridColorPair_20270101 != nil {
			jsonHeatgridColorPair_20270101, _ := datadog.Marshal(obj.HeatgridColorPair_20270101)
			if string(jsonHeatgridColorPair_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.HeatgridColorPair_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HeatgridColorPair_20270101 = nil
		}
	} else {
		obj.HeatgridColorPair_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.String = nil
		obj.HeatgridColorPair_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj HeatgridColor) MarshalJSON() ([]byte, error) {
	if obj.String != nil {
		return datadog.Marshal(&obj.String)
	}

	if obj.HeatgridColorPair_20270101 != nil {
		return datadog.Marshal(&obj.HeatgridColorPair_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *HeatgridColor) GetActualInstance() interface{} {
	if obj.String != nil {
		return obj.String
	}

	if obj.HeatgridColorPair_20270101 != nil {
		return obj.HeatgridColorPair_20270101
	}

	// all schemas are nil
	return nil
}
