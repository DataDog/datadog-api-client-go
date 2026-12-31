// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RetentionSearchCohortCriteriaTimeIntervalValue - Retention Search Cohort Criteria Time Interval Value.
type RetentionSearchCohortCriteriaTimeIntervalValue struct {
	CalendarIntervalDay_20270101   *CalendarIntervalDay
	CalendarIntervalWeek_20270101  *CalendarIntervalWeek
	CalendarIntervalMonth_20270101 *CalendarIntervalMonth

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// CalendarIntervalDay_20270101AsRetentionSearchCohortCriteriaTimeIntervalValue is a convenience function that returns CalendarIntervalDay wrapped in RetentionSearchCohortCriteriaTimeIntervalValue.
func CalendarIntervalDay_20270101AsRetentionSearchCohortCriteriaTimeIntervalValue(v *CalendarIntervalDay) RetentionSearchCohortCriteriaTimeIntervalValue {
	return RetentionSearchCohortCriteriaTimeIntervalValue{CalendarIntervalDay_20270101: v}
}

// CalendarIntervalWeek_20270101AsRetentionSearchCohortCriteriaTimeIntervalValue is a convenience function that returns CalendarIntervalWeek wrapped in RetentionSearchCohortCriteriaTimeIntervalValue.
func CalendarIntervalWeek_20270101AsRetentionSearchCohortCriteriaTimeIntervalValue(v *CalendarIntervalWeek) RetentionSearchCohortCriteriaTimeIntervalValue {
	return RetentionSearchCohortCriteriaTimeIntervalValue{CalendarIntervalWeek_20270101: v}
}

// CalendarIntervalMonth_20270101AsRetentionSearchCohortCriteriaTimeIntervalValue is a convenience function that returns CalendarIntervalMonth wrapped in RetentionSearchCohortCriteriaTimeIntervalValue.
func CalendarIntervalMonth_20270101AsRetentionSearchCohortCriteriaTimeIntervalValue(v *CalendarIntervalMonth) RetentionSearchCohortCriteriaTimeIntervalValue {
	return RetentionSearchCohortCriteriaTimeIntervalValue{CalendarIntervalMonth_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *RetentionSearchCohortCriteriaTimeIntervalValue) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into CalendarIntervalDay_20270101
	err = datadog.Unmarshal(data, &obj.CalendarIntervalDay_20270101)
	if err == nil {
		if obj.CalendarIntervalDay_20270101 != nil && obj.CalendarIntervalDay_20270101.UnparsedObject == nil {
			jsonCalendarIntervalDay_20270101, _ := datadog.Marshal(obj.CalendarIntervalDay_20270101)
			if string(jsonCalendarIntervalDay_20270101) == "{}" { // empty struct
				obj.CalendarIntervalDay_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CalendarIntervalDay_20270101 = nil
		}
	} else {
		obj.CalendarIntervalDay_20270101 = nil
	}

	// try to unmarshal data into CalendarIntervalWeek_20270101
	err = datadog.Unmarshal(data, &obj.CalendarIntervalWeek_20270101)
	if err == nil {
		if obj.CalendarIntervalWeek_20270101 != nil && obj.CalendarIntervalWeek_20270101.UnparsedObject == nil {
			jsonCalendarIntervalWeek_20270101, _ := datadog.Marshal(obj.CalendarIntervalWeek_20270101)
			if string(jsonCalendarIntervalWeek_20270101) == "{}" { // empty struct
				obj.CalendarIntervalWeek_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CalendarIntervalWeek_20270101 = nil
		}
	} else {
		obj.CalendarIntervalWeek_20270101 = nil
	}

	// try to unmarshal data into CalendarIntervalMonth_20270101
	err = datadog.Unmarshal(data, &obj.CalendarIntervalMonth_20270101)
	if err == nil {
		if obj.CalendarIntervalMonth_20270101 != nil && obj.CalendarIntervalMonth_20270101.UnparsedObject == nil {
			jsonCalendarIntervalMonth_20270101, _ := datadog.Marshal(obj.CalendarIntervalMonth_20270101)
			if string(jsonCalendarIntervalMonth_20270101) == "{}" { // empty struct
				obj.CalendarIntervalMonth_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CalendarIntervalMonth_20270101 = nil
		}
	} else {
		obj.CalendarIntervalMonth_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.CalendarIntervalDay_20270101 = nil
		obj.CalendarIntervalWeek_20270101 = nil
		obj.CalendarIntervalMonth_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj RetentionSearchCohortCriteriaTimeIntervalValue) MarshalJSON() ([]byte, error) {
	if obj.CalendarIntervalDay_20270101 != nil {
		return datadog.Marshal(&obj.CalendarIntervalDay_20270101)
	}

	if obj.CalendarIntervalWeek_20270101 != nil {
		return datadog.Marshal(&obj.CalendarIntervalWeek_20270101)
	}

	if obj.CalendarIntervalMonth_20270101 != nil {
		return datadog.Marshal(&obj.CalendarIntervalMonth_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *RetentionSearchCohortCriteriaTimeIntervalValue) GetActualInstance() interface{} {
	if obj.CalendarIntervalDay_20270101 != nil {
		return obj.CalendarIntervalDay_20270101
	}

	if obj.CalendarIntervalWeek_20270101 != nil {
		return obj.CalendarIntervalWeek_20270101
	}

	if obj.CalendarIntervalMonth_20270101 != nil {
		return obj.CalendarIntervalMonth_20270101
	}

	// all schemas are nil
	return nil
}
