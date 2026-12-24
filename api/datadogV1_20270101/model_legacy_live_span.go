// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyLiveSpan - Legacy Live Span.
type LegacyLiveSpan struct {
	TimeSpan_20270101           *TimeSpan
	LegacyLiveSpanEnum_20270101 *LegacyLiveSpanEnum

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TimeSpan_20270101AsLegacyLiveSpan is a convenience function that returns TimeSpan wrapped in LegacyLiveSpan.
func TimeSpan_20270101AsLegacyLiveSpan(v *TimeSpan) LegacyLiveSpan {
	return LegacyLiveSpan{TimeSpan_20270101: v}
}

// LegacyLiveSpanEnum_20270101AsLegacyLiveSpan is a convenience function that returns LegacyLiveSpanEnum wrapped in LegacyLiveSpan.
func LegacyLiveSpanEnum_20270101AsLegacyLiveSpan(v *LegacyLiveSpanEnum) LegacyLiveSpan {
	return LegacyLiveSpan{LegacyLiveSpanEnum_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *LegacyLiveSpan) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TimeSpan_20270101
	err = datadog.Unmarshal(data, &obj.TimeSpan_20270101)
	if err == nil {
		if obj.TimeSpan_20270101 != nil {
			jsonTimeSpan_20270101, _ := datadog.Marshal(obj.TimeSpan_20270101)
			if string(jsonTimeSpan_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.TimeSpan_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeSpan_20270101 = nil
		}
	} else {
		obj.TimeSpan_20270101 = nil
	}

	// try to unmarshal data into LegacyLiveSpanEnum_20270101
	err = datadog.Unmarshal(data, &obj.LegacyLiveSpanEnum_20270101)
	if err == nil {
		if obj.LegacyLiveSpanEnum_20270101 != nil {
			jsonLegacyLiveSpanEnum_20270101, _ := datadog.Marshal(obj.LegacyLiveSpanEnum_20270101)
			if string(jsonLegacyLiveSpanEnum_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.LegacyLiveSpanEnum_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LegacyLiveSpanEnum_20270101 = nil
		}
	} else {
		obj.LegacyLiveSpanEnum_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TimeSpan_20270101 = nil
		obj.LegacyLiveSpanEnum_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj LegacyLiveSpan) MarshalJSON() ([]byte, error) {
	if obj.TimeSpan_20270101 != nil {
		return datadog.Marshal(&obj.TimeSpan_20270101)
	}

	if obj.LegacyLiveSpanEnum_20270101 != nil {
		return datadog.Marshal(&obj.LegacyLiveSpanEnum_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *LegacyLiveSpan) GetActualInstance() interface{} {
	if obj.TimeSpan_20270101 != nil {
		return obj.TimeSpan_20270101
	}

	if obj.LegacyLiveSpanEnum_20270101 != nil {
		return obj.LegacyLiveSpanEnum_20270101
	}

	// all schemas are nil
	return nil
}
