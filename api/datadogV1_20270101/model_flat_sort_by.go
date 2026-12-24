// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FlatSortBy - Sort spec for the "flat" heatgrid nesting display.
//
// Flat mode means every series — regardless of which query or group-by
// produced it — is treated as a separate row. Sort is therefore defined by
// a single property:
//   - `value`: reduce each series' timeseries values to a scalar using
//     `aggregation`, then sort by that scalar.
//   - `label`: sort alphabetically by the series' display label.
type FlatSortBy struct {
	FlatSortByValue_20270101 *FlatSortByValue
	FlatSortByLabel_20270101 *FlatSortByLabel

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FlatSortByValue_20270101AsFlatSortBy is a convenience function that returns FlatSortByValue wrapped in FlatSortBy.
func FlatSortByValue_20270101AsFlatSortBy(v *FlatSortByValue) FlatSortBy {
	return FlatSortBy{FlatSortByValue_20270101: v}
}

// FlatSortByLabel_20270101AsFlatSortBy is a convenience function that returns FlatSortByLabel wrapped in FlatSortBy.
func FlatSortByLabel_20270101AsFlatSortBy(v *FlatSortByLabel) FlatSortBy {
	return FlatSortBy{FlatSortByLabel_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FlatSortBy) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FlatSortByValue_20270101
	err = datadog.Unmarshal(data, &obj.FlatSortByValue_20270101)
	if err == nil {
		if obj.FlatSortByValue_20270101 != nil && obj.FlatSortByValue_20270101.UnparsedObject == nil {
			jsonFlatSortByValue_20270101, _ := datadog.Marshal(obj.FlatSortByValue_20270101)
			if string(jsonFlatSortByValue_20270101) == "{}" { // empty struct
				obj.FlatSortByValue_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FlatSortByValue_20270101 = nil
		}
	} else {
		obj.FlatSortByValue_20270101 = nil
	}

	// try to unmarshal data into FlatSortByLabel_20270101
	err = datadog.Unmarshal(data, &obj.FlatSortByLabel_20270101)
	if err == nil {
		if obj.FlatSortByLabel_20270101 != nil && obj.FlatSortByLabel_20270101.UnparsedObject == nil {
			jsonFlatSortByLabel_20270101, _ := datadog.Marshal(obj.FlatSortByLabel_20270101)
			if string(jsonFlatSortByLabel_20270101) == "{}" { // empty struct
				obj.FlatSortByLabel_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FlatSortByLabel_20270101 = nil
		}
	} else {
		obj.FlatSortByLabel_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FlatSortByValue_20270101 = nil
		obj.FlatSortByLabel_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FlatSortBy) MarshalJSON() ([]byte, error) {
	if obj.FlatSortByValue_20270101 != nil {
		return datadog.Marshal(&obj.FlatSortByValue_20270101)
	}

	if obj.FlatSortByLabel_20270101 != nil {
		return datadog.Marshal(&obj.FlatSortByLabel_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FlatSortBy) GetActualInstance() interface{} {
	if obj.FlatSortByValue_20270101 != nil {
		return obj.FlatSortByValue_20270101
	}

	if obj.FlatSortByLabel_20270101 != nil {
		return obj.FlatSortByLabel_20270101
	}

	// all schemas are nil
	return nil
}
