// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ChangeDuration - Specifies the duration of the comparison period used to retrieve past data.
// This defines how far back in time the comparison should look.
//
// If the `type` is set to `'custom_timeframe'`, then the `custom_timeframe` field
// must also be provided to define the specific comparison range.
type ChangeDuration struct {
	ChangeDurationCustomTimeframe_20270101 *ChangeDurationCustomTimeframe
	ChangeDurationType_20270101            *ChangeDurationType

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ChangeDurationCustomTimeframe_20270101AsChangeDuration is a convenience function that returns ChangeDurationCustomTimeframe wrapped in ChangeDuration.
func ChangeDurationCustomTimeframe_20270101AsChangeDuration(v *ChangeDurationCustomTimeframe) ChangeDuration {
	return ChangeDuration{ChangeDurationCustomTimeframe_20270101: v}
}

// ChangeDurationType_20270101AsChangeDuration is a convenience function that returns ChangeDurationType wrapped in ChangeDuration.
func ChangeDurationType_20270101AsChangeDuration(v *ChangeDurationType) ChangeDuration {
	return ChangeDuration{ChangeDurationType_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ChangeDuration) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ChangeDurationCustomTimeframe_20270101
	err = datadog.Unmarshal(data, &obj.ChangeDurationCustomTimeframe_20270101)
	if err == nil {
		if obj.ChangeDurationCustomTimeframe_20270101 != nil && obj.ChangeDurationCustomTimeframe_20270101.UnparsedObject == nil {
			jsonChangeDurationCustomTimeframe_20270101, _ := datadog.Marshal(obj.ChangeDurationCustomTimeframe_20270101)
			if string(jsonChangeDurationCustomTimeframe_20270101) == "{}" { // empty struct
				obj.ChangeDurationCustomTimeframe_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ChangeDurationCustomTimeframe_20270101 = nil
		}
	} else {
		obj.ChangeDurationCustomTimeframe_20270101 = nil
	}

	// try to unmarshal data into ChangeDurationType_20270101
	err = datadog.Unmarshal(data, &obj.ChangeDurationType_20270101)
	if err == nil {
		if obj.ChangeDurationType_20270101 != nil && obj.ChangeDurationType_20270101.UnparsedObject == nil {
			jsonChangeDurationType_20270101, _ := datadog.Marshal(obj.ChangeDurationType_20270101)
			if string(jsonChangeDurationType_20270101) == "{}" { // empty struct
				obj.ChangeDurationType_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ChangeDurationType_20270101 = nil
		}
	} else {
		obj.ChangeDurationType_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ChangeDurationCustomTimeframe_20270101 = nil
		obj.ChangeDurationType_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ChangeDuration) MarshalJSON() ([]byte, error) {
	if obj.ChangeDurationCustomTimeframe_20270101 != nil {
		return datadog.Marshal(&obj.ChangeDurationCustomTimeframe_20270101)
	}

	if obj.ChangeDurationType_20270101 != nil {
		return datadog.Marshal(&obj.ChangeDurationType_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ChangeDuration) GetActualInstance() interface{} {
	if obj.ChangeDurationCustomTimeframe_20270101 != nil {
		return obj.ChangeDurationCustomTimeframe_20270101
	}

	if obj.ChangeDurationType_20270101 != nil {
		return obj.ChangeDurationType_20270101
	}

	// all schemas are nil
	return nil
}
