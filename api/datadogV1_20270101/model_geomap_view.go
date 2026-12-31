// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapView - Geomap View.
type GeomapView struct {
	GeomapViewFocus_20270101        *GeomapViewFocus
	GeomapViewCustomExtent_20270101 *GeomapViewCustomExtent

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// GeomapViewFocus_20270101AsGeomapView is a convenience function that returns GeomapViewFocus wrapped in GeomapView.
func GeomapViewFocus_20270101AsGeomapView(v *GeomapViewFocus) GeomapView {
	return GeomapView{GeomapViewFocus_20270101: v}
}

// GeomapViewCustomExtent_20270101AsGeomapView is a convenience function that returns GeomapViewCustomExtent wrapped in GeomapView.
func GeomapViewCustomExtent_20270101AsGeomapView(v *GeomapViewCustomExtent) GeomapView {
	return GeomapView{GeomapViewCustomExtent_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *GeomapView) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into GeomapViewFocus_20270101
	err = datadog.Unmarshal(data, &obj.GeomapViewFocus_20270101)
	if err == nil {
		if obj.GeomapViewFocus_20270101 != nil && obj.GeomapViewFocus_20270101.UnparsedObject == nil {
			jsonGeomapViewFocus_20270101, _ := datadog.Marshal(obj.GeomapViewFocus_20270101)
			if string(jsonGeomapViewFocus_20270101) == "{}" { // empty struct
				obj.GeomapViewFocus_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapViewFocus_20270101 = nil
		}
	} else {
		obj.GeomapViewFocus_20270101 = nil
	}

	// try to unmarshal data into GeomapViewCustomExtent_20270101
	err = datadog.Unmarshal(data, &obj.GeomapViewCustomExtent_20270101)
	if err == nil {
		if obj.GeomapViewCustomExtent_20270101 != nil && obj.GeomapViewCustomExtent_20270101.UnparsedObject == nil {
			jsonGeomapViewCustomExtent_20270101, _ := datadog.Marshal(obj.GeomapViewCustomExtent_20270101)
			if string(jsonGeomapViewCustomExtent_20270101) == "{}" { // empty struct
				obj.GeomapViewCustomExtent_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapViewCustomExtent_20270101 = nil
		}
	} else {
		obj.GeomapViewCustomExtent_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.GeomapViewFocus_20270101 = nil
		obj.GeomapViewCustomExtent_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj GeomapView) MarshalJSON() ([]byte, error) {
	if obj.GeomapViewFocus_20270101 != nil {
		return datadog.Marshal(&obj.GeomapViewFocus_20270101)
	}

	if obj.GeomapViewCustomExtent_20270101 != nil {
		return datadog.Marshal(&obj.GeomapViewCustomExtent_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *GeomapView) GetActualInstance() interface{} {
	if obj.GeomapViewFocus_20270101 != nil {
		return obj.GeomapViewFocus_20270101
	}

	if obj.GeomapViewCustomExtent_20270101 != nil {
		return obj.GeomapViewCustomExtent_20270101
	}

	// all schemas are nil
	return nil
}
