// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScatterplotProjectionDimensionsItemDimension - Scatterplot Projection Dimensions Item Dimension.
type ScatterplotProjectionDimensionsItemDimension struct {
	ScatterplotProjectionDimensionsItemDimensionGroup_20270101 *ScatterplotProjectionDimensionsItemDimensionGroup
	ScatterPlotDimension_20270101                              *ScatterPlotDimension

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ScatterplotProjectionDimensionsItemDimensionGroup_20270101AsScatterplotProjectionDimensionsItemDimension is a convenience function that returns ScatterplotProjectionDimensionsItemDimensionGroup wrapped in ScatterplotProjectionDimensionsItemDimension.
func ScatterplotProjectionDimensionsItemDimensionGroup_20270101AsScatterplotProjectionDimensionsItemDimension(v *ScatterplotProjectionDimensionsItemDimensionGroup) ScatterplotProjectionDimensionsItemDimension {
	return ScatterplotProjectionDimensionsItemDimension{ScatterplotProjectionDimensionsItemDimensionGroup_20270101: v}
}

// ScatterPlotDimension_20270101AsScatterplotProjectionDimensionsItemDimension is a convenience function that returns ScatterPlotDimension wrapped in ScatterplotProjectionDimensionsItemDimension.
func ScatterPlotDimension_20270101AsScatterplotProjectionDimensionsItemDimension(v *ScatterPlotDimension) ScatterplotProjectionDimensionsItemDimension {
	return ScatterplotProjectionDimensionsItemDimension{ScatterPlotDimension_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ScatterplotProjectionDimensionsItemDimension) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ScatterplotProjectionDimensionsItemDimensionGroup_20270101
	err = datadog.Unmarshal(data, &obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101)
	if err == nil {
		if obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 != nil {
			jsonScatterplotProjectionDimensionsItemDimensionGroup_20270101, _ := datadog.Marshal(obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101)
			if string(jsonScatterplotProjectionDimensionsItemDimensionGroup_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 = nil
		}
	} else {
		obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 = nil
	}

	// try to unmarshal data into ScatterPlotDimension_20270101
	err = datadog.Unmarshal(data, &obj.ScatterPlotDimension_20270101)
	if err == nil {
		if obj.ScatterPlotDimension_20270101 != nil {
			jsonScatterPlotDimension_20270101, _ := datadog.Marshal(obj.ScatterPlotDimension_20270101)
			if string(jsonScatterPlotDimension_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.ScatterPlotDimension_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterPlotDimension_20270101 = nil
		}
	} else {
		obj.ScatterPlotDimension_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 = nil
		obj.ScatterPlotDimension_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ScatterplotProjectionDimensionsItemDimension) MarshalJSON() ([]byte, error) {
	if obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 != nil {
		return datadog.Marshal(&obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101)
	}

	if obj.ScatterPlotDimension_20270101 != nil {
		return datadog.Marshal(&obj.ScatterPlotDimension_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ScatterplotProjectionDimensionsItemDimension) GetActualInstance() interface{} {
	if obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101 != nil {
		return obj.ScatterplotProjectionDimensionsItemDimensionGroup_20270101
	}

	if obj.ScatterPlotDimension_20270101 != nil {
		return obj.ScatterPlotDimension_20270101
	}

	// all schemas are nil
	return nil
}
