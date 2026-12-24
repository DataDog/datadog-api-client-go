// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CompositeSourceBaseQuery - Query types which can be used as base queries in the composite queries API
// These can be used as the left side of a joined query, which this API calls the base_query
type CompositeSourceBaseQuery struct {
	FormulaAndFunctionMetricQueryDefinition_20270101 *FormulaAndFunctionMetricQueryDefinition
	CompositeEventsPlatformQueryDefinition_20270101  *CompositeEventsPlatformQueryDefinition

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FormulaAndFunctionMetricQueryDefinition_20270101AsCompositeSourceBaseQuery is a convenience function that returns FormulaAndFunctionMetricQueryDefinition wrapped in CompositeSourceBaseQuery.
func FormulaAndFunctionMetricQueryDefinition_20270101AsCompositeSourceBaseQuery(v *FormulaAndFunctionMetricQueryDefinition) CompositeSourceBaseQuery {
	return CompositeSourceBaseQuery{FormulaAndFunctionMetricQueryDefinition_20270101: v}
}

// CompositeEventsPlatformQueryDefinition_20270101AsCompositeSourceBaseQuery is a convenience function that returns CompositeEventsPlatformQueryDefinition wrapped in CompositeSourceBaseQuery.
func CompositeEventsPlatformQueryDefinition_20270101AsCompositeSourceBaseQuery(v *CompositeEventsPlatformQueryDefinition) CompositeSourceBaseQuery {
	return CompositeSourceBaseQuery{CompositeEventsPlatformQueryDefinition_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *CompositeSourceBaseQuery) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FormulaAndFunctionMetricQueryDefinition_20270101
	err = datadog.Unmarshal(data, &obj.FormulaAndFunctionMetricQueryDefinition_20270101)
	if err == nil {
		if obj.FormulaAndFunctionMetricQueryDefinition_20270101 != nil && obj.FormulaAndFunctionMetricQueryDefinition_20270101.UnparsedObject == nil {
			jsonFormulaAndFunctionMetricQueryDefinition_20270101, _ := datadog.Marshal(obj.FormulaAndFunctionMetricQueryDefinition_20270101)
			if string(jsonFormulaAndFunctionMetricQueryDefinition_20270101) == "{}" { // empty struct
				obj.FormulaAndFunctionMetricQueryDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FormulaAndFunctionMetricQueryDefinition_20270101 = nil
		}
	} else {
		obj.FormulaAndFunctionMetricQueryDefinition_20270101 = nil
	}

	// try to unmarshal data into CompositeEventsPlatformQueryDefinition_20270101
	err = datadog.Unmarshal(data, &obj.CompositeEventsPlatformQueryDefinition_20270101)
	if err == nil {
		if obj.CompositeEventsPlatformQueryDefinition_20270101 != nil && obj.CompositeEventsPlatformQueryDefinition_20270101.UnparsedObject == nil {
			jsonCompositeEventsPlatformQueryDefinition_20270101, _ := datadog.Marshal(obj.CompositeEventsPlatformQueryDefinition_20270101)
			if string(jsonCompositeEventsPlatformQueryDefinition_20270101) == "{}" { // empty struct
				obj.CompositeEventsPlatformQueryDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CompositeEventsPlatformQueryDefinition_20270101 = nil
		}
	} else {
		obj.CompositeEventsPlatformQueryDefinition_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FormulaAndFunctionMetricQueryDefinition_20270101 = nil
		obj.CompositeEventsPlatformQueryDefinition_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj CompositeSourceBaseQuery) MarshalJSON() ([]byte, error) {
	if obj.FormulaAndFunctionMetricQueryDefinition_20270101 != nil {
		return datadog.Marshal(&obj.FormulaAndFunctionMetricQueryDefinition_20270101)
	}

	if obj.CompositeEventsPlatformQueryDefinition_20270101 != nil {
		return datadog.Marshal(&obj.CompositeEventsPlatformQueryDefinition_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *CompositeSourceBaseQuery) GetActualInstance() interface{} {
	if obj.FormulaAndFunctionMetricQueryDefinition_20270101 != nil {
		return obj.FormulaAndFunctionMetricQueryDefinition_20270101
	}

	if obj.CompositeEventsPlatformQueryDefinition_20270101 != nil {
		return obj.CompositeEventsPlatformQueryDefinition_20270101
	}

	// all schemas are nil
	return nil
}
