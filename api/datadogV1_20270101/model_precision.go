// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// Precision - The precision to round to. '*' denotes maximum precision (10).
// In the Query Table, 'integer' means integers are formatted as strings.
type Precision struct {
	Float64                *float64
	PrecisionEnum_20270101 *PrecisionEnum

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// Float64AsPrecision is a convenience function that returns float64 wrapped in Precision.
func Float64AsPrecision(v *float64) Precision {
	return Precision{Float64: v}
}

// PrecisionEnum_20270101AsPrecision is a convenience function that returns PrecisionEnum wrapped in Precision.
func PrecisionEnum_20270101AsPrecision(v *PrecisionEnum) Precision {
	return Precision{PrecisionEnum_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *Precision) UnmarshalJSON(data []byte) error {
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

	// try to unmarshal data into PrecisionEnum_20270101
	err = datadog.Unmarshal(data, &obj.PrecisionEnum_20270101)
	if err == nil {
		if obj.PrecisionEnum_20270101 != nil {
			jsonPrecisionEnum_20270101, _ := datadog.Marshal(obj.PrecisionEnum_20270101)
			if string(jsonPrecisionEnum_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.PrecisionEnum_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.PrecisionEnum_20270101 = nil
		}
	} else {
		obj.PrecisionEnum_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.Float64 = nil
		obj.PrecisionEnum_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj Precision) MarshalJSON() ([]byte, error) {
	if obj.Float64 != nil {
		return datadog.Marshal(&obj.Float64)
	}

	if obj.PrecisionEnum_20270101 != nil {
		return datadog.Marshal(&obj.PrecisionEnum_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *Precision) GetActualInstance() interface{} {
	if obj.Float64 != nil {
		return obj.Float64
	}

	if obj.PrecisionEnum_20270101 != nil {
		return obj.PrecisionEnum_20270101
	}

	// all schemas are nil
	return nil
}
