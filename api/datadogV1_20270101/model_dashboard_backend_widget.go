// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DashboardBackendWidget - Dashboard Backend Widget.
type DashboardBackendWidget struct {
	StandardDashboardBackendWidget_20270101 *StandardDashboardBackendWidget
	WildcardBackendWidget_20270101          *WildcardBackendWidget

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// StandardDashboardBackendWidget_20270101AsDashboardBackendWidget is a convenience function that returns StandardDashboardBackendWidget wrapped in DashboardBackendWidget.
func StandardDashboardBackendWidget_20270101AsDashboardBackendWidget(v *StandardDashboardBackendWidget) DashboardBackendWidget {
	return DashboardBackendWidget{StandardDashboardBackendWidget_20270101: v}
}

// WildcardBackendWidget_20270101AsDashboardBackendWidget is a convenience function that returns WildcardBackendWidget wrapped in DashboardBackendWidget.
func WildcardBackendWidget_20270101AsDashboardBackendWidget(v *WildcardBackendWidget) DashboardBackendWidget {
	return DashboardBackendWidget{WildcardBackendWidget_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *DashboardBackendWidget) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into StandardDashboardBackendWidget_20270101
	err = datadog.Unmarshal(data, &obj.StandardDashboardBackendWidget_20270101)
	if err == nil {
		if obj.StandardDashboardBackendWidget_20270101 != nil && obj.StandardDashboardBackendWidget_20270101.UnparsedObject == nil {
			jsonStandardDashboardBackendWidget_20270101, _ := datadog.Marshal(obj.StandardDashboardBackendWidget_20270101)
			if string(jsonStandardDashboardBackendWidget_20270101) == "{}" { // empty struct
				obj.StandardDashboardBackendWidget_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.StandardDashboardBackendWidget_20270101 = nil
		}
	} else {
		obj.StandardDashboardBackendWidget_20270101 = nil
	}

	// try to unmarshal data into WildcardBackendWidget_20270101
	err = datadog.Unmarshal(data, &obj.WildcardBackendWidget_20270101)
	if err == nil {
		if obj.WildcardBackendWidget_20270101 != nil && obj.WildcardBackendWidget_20270101.UnparsedObject == nil {
			jsonWildcardBackendWidget_20270101, _ := datadog.Marshal(obj.WildcardBackendWidget_20270101)
			if string(jsonWildcardBackendWidget_20270101) == "{}" { // empty struct
				obj.WildcardBackendWidget_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WildcardBackendWidget_20270101 = nil
		}
	} else {
		obj.WildcardBackendWidget_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.StandardDashboardBackendWidget_20270101 = nil
		obj.WildcardBackendWidget_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj DashboardBackendWidget) MarshalJSON() ([]byte, error) {
	if obj.StandardDashboardBackendWidget_20270101 != nil {
		return datadog.Marshal(&obj.StandardDashboardBackendWidget_20270101)
	}

	if obj.WildcardBackendWidget_20270101 != nil {
		return datadog.Marshal(&obj.WildcardBackendWidget_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *DashboardBackendWidget) GetActualInstance() interface{} {
	if obj.StandardDashboardBackendWidget_20270101 != nil {
		return obj.StandardDashboardBackendWidget_20270101
	}

	if obj.WildcardBackendWidget_20270101 != nil {
		return obj.WildcardBackendWidget_20270101
	}

	// all schemas are nil
	return nil
}
