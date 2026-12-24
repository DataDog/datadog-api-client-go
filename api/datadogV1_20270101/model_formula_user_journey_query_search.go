// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FormulaUserJourneyQuerySearch - Formula User Journey Query Search.
type FormulaUserJourneyQuerySearch struct {
	GraphQuerySearch_20270101  *GraphQuerySearch
	UserJourneySearch_20270101 *UserJourneySearch

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// GraphQuerySearch_20270101AsFormulaUserJourneyQuerySearch is a convenience function that returns GraphQuerySearch wrapped in FormulaUserJourneyQuerySearch.
func GraphQuerySearch_20270101AsFormulaUserJourneyQuerySearch(v *GraphQuerySearch) FormulaUserJourneyQuerySearch {
	return FormulaUserJourneyQuerySearch{GraphQuerySearch_20270101: v}
}

// UserJourneySearch_20270101AsFormulaUserJourneyQuerySearch is a convenience function that returns UserJourneySearch wrapped in FormulaUserJourneyQuerySearch.
func UserJourneySearch_20270101AsFormulaUserJourneyQuerySearch(v *UserJourneySearch) FormulaUserJourneyQuerySearch {
	return FormulaUserJourneyQuerySearch{UserJourneySearch_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FormulaUserJourneyQuerySearch) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into GraphQuerySearch_20270101
	err = datadog.Unmarshal(data, &obj.GraphQuerySearch_20270101)
	if err == nil {
		if obj.GraphQuerySearch_20270101 != nil && obj.GraphQuerySearch_20270101.UnparsedObject == nil {
			jsonGraphQuerySearch_20270101, _ := datadog.Marshal(obj.GraphQuerySearch_20270101)
			if string(jsonGraphQuerySearch_20270101) == "{}" { // empty struct
				obj.GraphQuerySearch_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GraphQuerySearch_20270101 = nil
		}
	} else {
		obj.GraphQuerySearch_20270101 = nil
	}

	// try to unmarshal data into UserJourneySearch_20270101
	err = datadog.Unmarshal(data, &obj.UserJourneySearch_20270101)
	if err == nil {
		if obj.UserJourneySearch_20270101 != nil && obj.UserJourneySearch_20270101.UnparsedObject == nil {
			jsonUserJourneySearch_20270101, _ := datadog.Marshal(obj.UserJourneySearch_20270101)
			if string(jsonUserJourneySearch_20270101) == "{}" { // empty struct
				obj.UserJourneySearch_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.UserJourneySearch_20270101 = nil
		}
	} else {
		obj.UserJourneySearch_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.GraphQuerySearch_20270101 = nil
		obj.UserJourneySearch_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FormulaUserJourneyQuerySearch) MarshalJSON() ([]byte, error) {
	if obj.GraphQuerySearch_20270101 != nil {
		return datadog.Marshal(&obj.GraphQuerySearch_20270101)
	}

	if obj.UserJourneySearch_20270101 != nil {
		return datadog.Marshal(&obj.UserJourneySearch_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FormulaUserJourneyQuerySearch) GetActualInstance() interface{} {
	if obj.GraphQuerySearch_20270101 != nil {
		return obj.GraphQuerySearch_20270101
	}

	if obj.UserJourneySearch_20270101 != nil {
		return obj.UserJourneySearch_20270101
	}

	// all schemas are nil
	return nil
}
