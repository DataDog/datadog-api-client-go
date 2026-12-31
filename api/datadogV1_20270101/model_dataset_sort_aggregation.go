// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DatasetSortAggregation - The aggregation to use for sorting. Can be one of the EventsAggregation enum values or 'group' to sort on a grouping column
type DatasetSortAggregation struct {
	DatasetSortAggregationEnum_20270101 *DatasetSortAggregationEnum
	EventsAggregator_20270101           *EventsAggregator

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// DatasetSortAggregationEnum_20270101AsDatasetSortAggregation is a convenience function that returns DatasetSortAggregationEnum wrapped in DatasetSortAggregation.
func DatasetSortAggregationEnum_20270101AsDatasetSortAggregation(v *DatasetSortAggregationEnum) DatasetSortAggregation {
	return DatasetSortAggregation{DatasetSortAggregationEnum_20270101: v}
}

// EventsAggregator_20270101AsDatasetSortAggregation is a convenience function that returns EventsAggregator wrapped in DatasetSortAggregation.
func EventsAggregator_20270101AsDatasetSortAggregation(v *EventsAggregator) DatasetSortAggregation {
	return DatasetSortAggregation{EventsAggregator_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *DatasetSortAggregation) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into DatasetSortAggregationEnum_20270101
	err = datadog.Unmarshal(data, &obj.DatasetSortAggregationEnum_20270101)
	if err == nil {
		if obj.DatasetSortAggregationEnum_20270101 != nil {
			jsonDatasetSortAggregationEnum_20270101, _ := datadog.Marshal(obj.DatasetSortAggregationEnum_20270101)
			if string(jsonDatasetSortAggregationEnum_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.DatasetSortAggregationEnum_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DatasetSortAggregationEnum_20270101 = nil
		}
	} else {
		obj.DatasetSortAggregationEnum_20270101 = nil
	}

	// try to unmarshal data into EventsAggregator_20270101
	err = datadog.Unmarshal(data, &obj.EventsAggregator_20270101)
	if err == nil {
		if obj.EventsAggregator_20270101 != nil && obj.EventsAggregator_20270101.UnparsedObject == nil {
			jsonEventsAggregator_20270101, _ := datadog.Marshal(obj.EventsAggregator_20270101)
			if string(jsonEventsAggregator_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.EventsAggregator_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EventsAggregator_20270101 = nil
		}
	} else {
		obj.EventsAggregator_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.DatasetSortAggregationEnum_20270101 = nil
		obj.EventsAggregator_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj DatasetSortAggregation) MarshalJSON() ([]byte, error) {
	if obj.DatasetSortAggregationEnum_20270101 != nil {
		return datadog.Marshal(&obj.DatasetSortAggregationEnum_20270101)
	}

	if obj.EventsAggregator_20270101 != nil {
		return datadog.Marshal(&obj.EventsAggregator_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *DatasetSortAggregation) GetActualInstance() interface{} {
	if obj.DatasetSortAggregationEnum_20270101 != nil {
		return obj.DatasetSortAggregationEnum_20270101
	}

	if obj.EventsAggregator_20270101 != nil {
		return obj.EventsAggregator_20270101
	}

	// all schemas are nil
	return nil
}
