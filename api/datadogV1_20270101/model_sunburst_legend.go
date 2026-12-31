// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SunburstLegend - Sunburst Legend.
type SunburstLegend struct {
	SunburstLegendAutomatic_20270101 *SunburstLegendAutomatic
	SunburstKnownLegend_20270101     *SunburstKnownLegend

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// SunburstLegendAutomatic_20270101AsSunburstLegend is a convenience function that returns SunburstLegendAutomatic wrapped in SunburstLegend.
func SunburstLegendAutomatic_20270101AsSunburstLegend(v *SunburstLegendAutomatic) SunburstLegend {
	return SunburstLegend{SunburstLegendAutomatic_20270101: v}
}

// SunburstKnownLegend_20270101AsSunburstLegend is a convenience function that returns SunburstKnownLegend wrapped in SunburstLegend.
func SunburstKnownLegend_20270101AsSunburstLegend(v *SunburstKnownLegend) SunburstLegend {
	return SunburstLegend{SunburstKnownLegend_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *SunburstLegend) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into SunburstLegendAutomatic_20270101
	err = datadog.Unmarshal(data, &obj.SunburstLegendAutomatic_20270101)
	if err == nil {
		if obj.SunburstLegendAutomatic_20270101 != nil && obj.SunburstLegendAutomatic_20270101.UnparsedObject == nil {
			jsonSunburstLegendAutomatic_20270101, _ := datadog.Marshal(obj.SunburstLegendAutomatic_20270101)
			if string(jsonSunburstLegendAutomatic_20270101) == "{}" { // empty struct
				obj.SunburstLegendAutomatic_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SunburstLegendAutomatic_20270101 = nil
		}
	} else {
		obj.SunburstLegendAutomatic_20270101 = nil
	}

	// try to unmarshal data into SunburstKnownLegend_20270101
	err = datadog.Unmarshal(data, &obj.SunburstKnownLegend_20270101)
	if err == nil {
		if obj.SunburstKnownLegend_20270101 != nil && obj.SunburstKnownLegend_20270101.UnparsedObject == nil {
			jsonSunburstKnownLegend_20270101, _ := datadog.Marshal(obj.SunburstKnownLegend_20270101)
			if string(jsonSunburstKnownLegend_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.SunburstKnownLegend_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SunburstKnownLegend_20270101 = nil
		}
	} else {
		obj.SunburstKnownLegend_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.SunburstLegendAutomatic_20270101 = nil
		obj.SunburstKnownLegend_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj SunburstLegend) MarshalJSON() ([]byte, error) {
	if obj.SunburstLegendAutomatic_20270101 != nil {
		return datadog.Marshal(&obj.SunburstLegendAutomatic_20270101)
	}

	if obj.SunburstKnownLegend_20270101 != nil {
		return datadog.Marshal(&obj.SunburstKnownLegend_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *SunburstLegend) GetActualInstance() interface{} {
	if obj.SunburstLegendAutomatic_20270101 != nil {
		return obj.SunburstLegendAutomatic_20270101
	}

	if obj.SunburstKnownLegend_20270101 != nil {
		return obj.SunburstKnownLegend_20270101
	}

	// all schemas are nil
	return nil
}
