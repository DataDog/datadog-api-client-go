// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SunburstKnownLegend - Sunburst Known Legend.
type SunburstKnownLegend struct {
	SunburstKnownLegendTable_20270101  *SunburstKnownLegendTable
	SunburstKnownLegendInline_20270101 *SunburstKnownLegendInline
	SunburstKnownLegendNone_20270101   *SunburstKnownLegendNone

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// SunburstKnownLegendTable_20270101AsSunburstKnownLegend is a convenience function that returns SunburstKnownLegendTable wrapped in SunburstKnownLegend.
func SunburstKnownLegendTable_20270101AsSunburstKnownLegend(v *SunburstKnownLegendTable) SunburstKnownLegend {
	return SunburstKnownLegend{SunburstKnownLegendTable_20270101: v}
}

// SunburstKnownLegendInline_20270101AsSunburstKnownLegend is a convenience function that returns SunburstKnownLegendInline wrapped in SunburstKnownLegend.
func SunburstKnownLegendInline_20270101AsSunburstKnownLegend(v *SunburstKnownLegendInline) SunburstKnownLegend {
	return SunburstKnownLegend{SunburstKnownLegendInline_20270101: v}
}

// SunburstKnownLegendNone_20270101AsSunburstKnownLegend is a convenience function that returns SunburstKnownLegendNone wrapped in SunburstKnownLegend.
func SunburstKnownLegendNone_20270101AsSunburstKnownLegend(v *SunburstKnownLegendNone) SunburstKnownLegend {
	return SunburstKnownLegend{SunburstKnownLegendNone_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *SunburstKnownLegend) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into SunburstKnownLegendTable_20270101
	err = datadog.Unmarshal(data, &obj.SunburstKnownLegendTable_20270101)
	if err == nil {
		if obj.SunburstKnownLegendTable_20270101 != nil && obj.SunburstKnownLegendTable_20270101.UnparsedObject == nil {
			jsonSunburstKnownLegendTable_20270101, _ := datadog.Marshal(obj.SunburstKnownLegendTable_20270101)
			if string(jsonSunburstKnownLegendTable_20270101) == "{}" { // empty struct
				obj.SunburstKnownLegendTable_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SunburstKnownLegendTable_20270101 = nil
		}
	} else {
		obj.SunburstKnownLegendTable_20270101 = nil
	}

	// try to unmarshal data into SunburstKnownLegendInline_20270101
	err = datadog.Unmarshal(data, &obj.SunburstKnownLegendInline_20270101)
	if err == nil {
		if obj.SunburstKnownLegendInline_20270101 != nil && obj.SunburstKnownLegendInline_20270101.UnparsedObject == nil {
			jsonSunburstKnownLegendInline_20270101, _ := datadog.Marshal(obj.SunburstKnownLegendInline_20270101)
			if string(jsonSunburstKnownLegendInline_20270101) == "{}" { // empty struct
				obj.SunburstKnownLegendInline_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SunburstKnownLegendInline_20270101 = nil
		}
	} else {
		obj.SunburstKnownLegendInline_20270101 = nil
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
		obj.SunburstKnownLegendTable_20270101 = nil
		obj.SunburstKnownLegendInline_20270101 = nil
		obj.SunburstKnownLegendNone_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj SunburstKnownLegend) MarshalJSON() ([]byte, error) {
	if obj.SunburstKnownLegendTable_20270101 != nil {
		return datadog.Marshal(&obj.SunburstKnownLegendTable_20270101)
	}

	if obj.SunburstKnownLegendInline_20270101 != nil {
		return datadog.Marshal(&obj.SunburstKnownLegendInline_20270101)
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
func (obj *SunburstKnownLegend) GetActualInstance() interface{} {
	if obj.SunburstKnownLegendTable_20270101 != nil {
		return obj.SunburstKnownLegendTable_20270101
	}

	if obj.SunburstKnownLegendInline_20270101 != nil {
		return obj.SunburstKnownLegendInline_20270101
	}

	if obj.SunburstKnownLegendNone_20270101 != nil {
		return obj.SunburstKnownLegendNone_20270101
	}

	// all schemas are nil
	return nil
}
