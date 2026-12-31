// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetTime - Widget Time.
type WidgetTime struct {
	WidgetTimeFixed_20270101    *WidgetTimeFixed
	WidgetTimeLive_20270101     *WidgetTimeLive
	WidgetTimeVariant3_20270101 *WidgetTimeVariant3
	WidgetTimeLiveSpan_20270101 *WidgetTimeLiveSpan
	WidgetTimeVariant5_20270101 *WidgetTimeVariant5

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// WidgetTimeFixed_20270101AsWidgetTime is a convenience function that returns WidgetTimeFixed wrapped in WidgetTime.
func WidgetTimeFixed_20270101AsWidgetTime(v *WidgetTimeFixed) WidgetTime {
	return WidgetTime{WidgetTimeFixed_20270101: v}
}

// WidgetTimeLive_20270101AsWidgetTime is a convenience function that returns WidgetTimeLive wrapped in WidgetTime.
func WidgetTimeLive_20270101AsWidgetTime(v *WidgetTimeLive) WidgetTime {
	return WidgetTime{WidgetTimeLive_20270101: v}
}

// WidgetTimeVariant3_20270101AsWidgetTime is a convenience function that returns WidgetTimeVariant3 wrapped in WidgetTime.
func WidgetTimeVariant3_20270101AsWidgetTime(v *WidgetTimeVariant3) WidgetTime {
	return WidgetTime{WidgetTimeVariant3_20270101: v}
}

// WidgetTimeLiveSpan_20270101AsWidgetTime is a convenience function that returns WidgetTimeLiveSpan wrapped in WidgetTime.
func WidgetTimeLiveSpan_20270101AsWidgetTime(v *WidgetTimeLiveSpan) WidgetTime {
	return WidgetTime{WidgetTimeLiveSpan_20270101: v}
}

// WidgetTimeVariant5_20270101AsWidgetTime is a convenience function that returns WidgetTimeVariant5 wrapped in WidgetTime.
func WidgetTimeVariant5_20270101AsWidgetTime(v *WidgetTimeVariant5) WidgetTime {
	return WidgetTime{WidgetTimeVariant5_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *WidgetTime) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into WidgetTimeFixed_20270101
	err = datadog.Unmarshal(data, &obj.WidgetTimeFixed_20270101)
	if err == nil {
		if obj.WidgetTimeFixed_20270101 != nil && obj.WidgetTimeFixed_20270101.UnparsedObject == nil {
			jsonWidgetTimeFixed_20270101, _ := datadog.Marshal(obj.WidgetTimeFixed_20270101)
			if string(jsonWidgetTimeFixed_20270101) == "{}" { // empty struct
				obj.WidgetTimeFixed_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WidgetTimeFixed_20270101 = nil
		}
	} else {
		obj.WidgetTimeFixed_20270101 = nil
	}

	// try to unmarshal data into WidgetTimeLive_20270101
	err = datadog.Unmarshal(data, &obj.WidgetTimeLive_20270101)
	if err == nil {
		if obj.WidgetTimeLive_20270101 != nil && obj.WidgetTimeLive_20270101.UnparsedObject == nil {
			jsonWidgetTimeLive_20270101, _ := datadog.Marshal(obj.WidgetTimeLive_20270101)
			if string(jsonWidgetTimeLive_20270101) == "{}" { // empty struct
				obj.WidgetTimeLive_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WidgetTimeLive_20270101 = nil
		}
	} else {
		obj.WidgetTimeLive_20270101 = nil
	}

	// try to unmarshal data into WidgetTimeVariant3_20270101
	err = datadog.Unmarshal(data, &obj.WidgetTimeVariant3_20270101)
	if err == nil {
		if obj.WidgetTimeVariant3_20270101 != nil && obj.WidgetTimeVariant3_20270101.UnparsedObject == nil {
			jsonWidgetTimeVariant3_20270101, _ := datadog.Marshal(obj.WidgetTimeVariant3_20270101)
			if string(jsonWidgetTimeVariant3_20270101) == "{}" { // empty struct
				obj.WidgetTimeVariant3_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WidgetTimeVariant3_20270101 = nil
		}
	} else {
		obj.WidgetTimeVariant3_20270101 = nil
	}

	// try to unmarshal data into WidgetTimeLiveSpan_20270101
	err = datadog.Unmarshal(data, &obj.WidgetTimeLiveSpan_20270101)
	if err == nil {
		if obj.WidgetTimeLiveSpan_20270101 != nil && obj.WidgetTimeLiveSpan_20270101.UnparsedObject == nil {
			jsonWidgetTimeLiveSpan_20270101, _ := datadog.Marshal(obj.WidgetTimeLiveSpan_20270101)
			if string(jsonWidgetTimeLiveSpan_20270101) == "{}" { // empty struct
				obj.WidgetTimeLiveSpan_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WidgetTimeLiveSpan_20270101 = nil
		}
	} else {
		obj.WidgetTimeLiveSpan_20270101 = nil
	}

	// try to unmarshal data into WidgetTimeVariant5_20270101
	err = datadog.Unmarshal(data, &obj.WidgetTimeVariant5_20270101)
	if err == nil {
		if obj.WidgetTimeVariant5_20270101 != nil && obj.WidgetTimeVariant5_20270101.UnparsedObject == nil {
			jsonWidgetTimeVariant5_20270101, _ := datadog.Marshal(obj.WidgetTimeVariant5_20270101)
			if string(jsonWidgetTimeVariant5_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.WidgetTimeVariant5_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WidgetTimeVariant5_20270101 = nil
		}
	} else {
		obj.WidgetTimeVariant5_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.WidgetTimeFixed_20270101 = nil
		obj.WidgetTimeLive_20270101 = nil
		obj.WidgetTimeVariant3_20270101 = nil
		obj.WidgetTimeLiveSpan_20270101 = nil
		obj.WidgetTimeVariant5_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj WidgetTime) MarshalJSON() ([]byte, error) {
	if obj.WidgetTimeFixed_20270101 != nil {
		return datadog.Marshal(&obj.WidgetTimeFixed_20270101)
	}

	if obj.WidgetTimeLive_20270101 != nil {
		return datadog.Marshal(&obj.WidgetTimeLive_20270101)
	}

	if obj.WidgetTimeVariant3_20270101 != nil {
		return datadog.Marshal(&obj.WidgetTimeVariant3_20270101)
	}

	if obj.WidgetTimeLiveSpan_20270101 != nil {
		return datadog.Marshal(&obj.WidgetTimeLiveSpan_20270101)
	}

	if obj.WidgetTimeVariant5_20270101 != nil {
		return datadog.Marshal(&obj.WidgetTimeVariant5_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *WidgetTime) GetActualInstance() interface{} {
	if obj.WidgetTimeFixed_20270101 != nil {
		return obj.WidgetTimeFixed_20270101
	}

	if obj.WidgetTimeLive_20270101 != nil {
		return obj.WidgetTimeLive_20270101
	}

	if obj.WidgetTimeVariant3_20270101 != nil {
		return obj.WidgetTimeVariant3_20270101
	}

	if obj.WidgetTimeLiveSpan_20270101 != nil {
		return obj.WidgetTimeLiveSpan_20270101
	}

	if obj.WidgetTimeVariant5_20270101 != nil {
		return obj.WidgetTimeVariant5_20270101
	}

	// all schemas are nil
	return nil
}
