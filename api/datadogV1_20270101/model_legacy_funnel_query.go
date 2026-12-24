// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyFunnelQuery - The legacy funnel is still used by RUM Funnel users, but no further feature updates will be made to it.
type LegacyFunnelQuery struct {
	LegacyProductAnalyticsFunnelQuery_20270101 *LegacyProductAnalyticsFunnelQuery
	LegacyRumFunnelQuery_20270101              *LegacyRumFunnelQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// LegacyProductAnalyticsFunnelQuery_20270101AsLegacyFunnelQuery is a convenience function that returns LegacyProductAnalyticsFunnelQuery wrapped in LegacyFunnelQuery.
func LegacyProductAnalyticsFunnelQuery_20270101AsLegacyFunnelQuery(v *LegacyProductAnalyticsFunnelQuery) LegacyFunnelQuery {
	return LegacyFunnelQuery{LegacyProductAnalyticsFunnelQuery_20270101: v}
}

// LegacyRumFunnelQuery_20270101AsLegacyFunnelQuery is a convenience function that returns LegacyRumFunnelQuery wrapped in LegacyFunnelQuery.
func LegacyRumFunnelQuery_20270101AsLegacyFunnelQuery(v *LegacyRumFunnelQuery) LegacyFunnelQuery {
	return LegacyFunnelQuery{LegacyRumFunnelQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *LegacyFunnelQuery) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into LegacyProductAnalyticsFunnelQuery_20270101
	err = datadog.Unmarshal(data, &obj.LegacyProductAnalyticsFunnelQuery_20270101)
	if err == nil {
		if obj.LegacyProductAnalyticsFunnelQuery_20270101 != nil && obj.LegacyProductAnalyticsFunnelQuery_20270101.UnparsedObject == nil {
			jsonLegacyProductAnalyticsFunnelQuery_20270101, _ := datadog.Marshal(obj.LegacyProductAnalyticsFunnelQuery_20270101)
			if string(jsonLegacyProductAnalyticsFunnelQuery_20270101) == "{}" { // empty struct
				obj.LegacyProductAnalyticsFunnelQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LegacyProductAnalyticsFunnelQuery_20270101 = nil
		}
	} else {
		obj.LegacyProductAnalyticsFunnelQuery_20270101 = nil
	}

	// try to unmarshal data into LegacyRumFunnelQuery_20270101
	err = datadog.Unmarshal(data, &obj.LegacyRumFunnelQuery_20270101)
	if err == nil {
		if obj.LegacyRumFunnelQuery_20270101 != nil && obj.LegacyRumFunnelQuery_20270101.UnparsedObject == nil {
			jsonLegacyRumFunnelQuery_20270101, _ := datadog.Marshal(obj.LegacyRumFunnelQuery_20270101)
			if string(jsonLegacyRumFunnelQuery_20270101) == "{}" { // empty struct
				obj.LegacyRumFunnelQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LegacyRumFunnelQuery_20270101 = nil
		}
	} else {
		obj.LegacyRumFunnelQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.LegacyProductAnalyticsFunnelQuery_20270101 = nil
		obj.LegacyRumFunnelQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj LegacyFunnelQuery) MarshalJSON() ([]byte, error) {
	if obj.LegacyProductAnalyticsFunnelQuery_20270101 != nil {
		return datadog.Marshal(&obj.LegacyProductAnalyticsFunnelQuery_20270101)
	}

	if obj.LegacyRumFunnelQuery_20270101 != nil {
		return datadog.Marshal(&obj.LegacyRumFunnelQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *LegacyFunnelQuery) GetActualInstance() interface{} {
	if obj.LegacyProductAnalyticsFunnelQuery_20270101 != nil {
		return obj.LegacyProductAnalyticsFunnelQuery_20270101
	}

	if obj.LegacyRumFunnelQuery_20270101 != nil {
		return obj.LegacyRumFunnelQuery_20270101
	}

	// all schemas are nil
	return nil
}
