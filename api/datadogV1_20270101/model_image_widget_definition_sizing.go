// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ImageWidgetDefinitionSizing - How to size the image in the widget, mapped to CSS `object-fit`: `fill`, `contain` (default), `cover`, `none`, or `scale-down`. Legacy aliases `zoom`, `fit`, and `center` are also accepted; numeric values are accepted for legacy compatibility but have no effect.
type ImageWidgetDefinitionSizing struct {
	Float64              *float64
	ImageSizing_20270101 *ImageSizing

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// Float64AsImageWidgetDefinitionSizing is a convenience function that returns float64 wrapped in ImageWidgetDefinitionSizing.
func Float64AsImageWidgetDefinitionSizing(v *float64) ImageWidgetDefinitionSizing {
	return ImageWidgetDefinitionSizing{Float64: v}
}

// ImageSizing_20270101AsImageWidgetDefinitionSizing is a convenience function that returns ImageSizing wrapped in ImageWidgetDefinitionSizing.
func ImageSizing_20270101AsImageWidgetDefinitionSizing(v *ImageSizing) ImageWidgetDefinitionSizing {
	return ImageWidgetDefinitionSizing{ImageSizing_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ImageWidgetDefinitionSizing) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into Float64
	err = datadog.Unmarshal(data, &obj.Float64)
	if err == nil {
		if obj.Float64 != nil {
			jsonFloat64, _ := datadog.Marshal(obj.Float64)
			if string(jsonFloat64) == "{}" { // empty struct
				obj.Float64 = nil
			} else {
				match++
			}
		} else {
			obj.Float64 = nil
		}
	} else {
		obj.Float64 = nil
	}

	// try to unmarshal data into ImageSizing_20270101
	err = datadog.Unmarshal(data, &obj.ImageSizing_20270101)
	if err == nil {
		if obj.ImageSizing_20270101 != nil {
			jsonImageSizing_20270101, _ := datadog.Marshal(obj.ImageSizing_20270101)
			if string(jsonImageSizing_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.ImageSizing_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ImageSizing_20270101 = nil
		}
	} else {
		obj.ImageSizing_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.Float64 = nil
		obj.ImageSizing_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ImageWidgetDefinitionSizing) MarshalJSON() ([]byte, error) {
	if obj.Float64 != nil {
		return datadog.Marshal(&obj.Float64)
	}

	if obj.ImageSizing_20270101 != nil {
		return datadog.Marshal(&obj.ImageSizing_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ImageWidgetDefinitionSizing) GetActualInstance() interface{} {
	if obj.Float64 != nil {
		return obj.Float64
	}

	if obj.ImageSizing_20270101 != nil {
		return obj.ImageSizing_20270101
	}

	// all schemas are nil
	return nil
}
