// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HostMapWidgetDefinitionRequests - List of widget requests.
type HostMapWidgetDefinitionRequests struct {
	MetricHostmapRequests_20270101        *MetricHostmapRequests
	HostmapInfrastructureRequest_20270101 *HostmapInfrastructureRequest
	HostmapDataProjectionRequest_20270101 *HostmapDataProjectionRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// MetricHostmapRequests_20270101AsHostMapWidgetDefinitionRequests is a convenience function that returns MetricHostmapRequests wrapped in HostMapWidgetDefinitionRequests.
func MetricHostmapRequests_20270101AsHostMapWidgetDefinitionRequests(v *MetricHostmapRequests) HostMapWidgetDefinitionRequests {
	return HostMapWidgetDefinitionRequests{MetricHostmapRequests_20270101: v}
}

// HostmapInfrastructureRequest_20270101AsHostMapWidgetDefinitionRequests is a convenience function that returns HostmapInfrastructureRequest wrapped in HostMapWidgetDefinitionRequests.
func HostmapInfrastructureRequest_20270101AsHostMapWidgetDefinitionRequests(v *HostmapInfrastructureRequest) HostMapWidgetDefinitionRequests {
	return HostMapWidgetDefinitionRequests{HostmapInfrastructureRequest_20270101: v}
}

// HostmapDataProjectionRequest_20270101AsHostMapWidgetDefinitionRequests is a convenience function that returns HostmapDataProjectionRequest wrapped in HostMapWidgetDefinitionRequests.
func HostmapDataProjectionRequest_20270101AsHostMapWidgetDefinitionRequests(v *HostmapDataProjectionRequest) HostMapWidgetDefinitionRequests {
	return HostMapWidgetDefinitionRequests{HostmapDataProjectionRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *HostMapWidgetDefinitionRequests) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into MetricHostmapRequests_20270101
	err = datadog.Unmarshal(data, &obj.MetricHostmapRequests_20270101)
	if err == nil {
		if obj.MetricHostmapRequests_20270101 != nil && obj.MetricHostmapRequests_20270101.UnparsedObject == nil {
			jsonMetricHostmapRequests_20270101, _ := datadog.Marshal(obj.MetricHostmapRequests_20270101)
			if string(jsonMetricHostmapRequests_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.MetricHostmapRequests_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.MetricHostmapRequests_20270101 = nil
		}
	} else {
		obj.MetricHostmapRequests_20270101 = nil
	}

	// try to unmarshal data into HostmapInfrastructureRequest_20270101
	err = datadog.Unmarshal(data, &obj.HostmapInfrastructureRequest_20270101)
	if err == nil {
		if obj.HostmapInfrastructureRequest_20270101 != nil && obj.HostmapInfrastructureRequest_20270101.UnparsedObject == nil {
			jsonHostmapInfrastructureRequest_20270101, _ := datadog.Marshal(obj.HostmapInfrastructureRequest_20270101)
			if string(jsonHostmapInfrastructureRequest_20270101) == "{}" { // empty struct
				obj.HostmapInfrastructureRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HostmapInfrastructureRequest_20270101 = nil
		}
	} else {
		obj.HostmapInfrastructureRequest_20270101 = nil
	}

	// try to unmarshal data into HostmapDataProjectionRequest_20270101
	err = datadog.Unmarshal(data, &obj.HostmapDataProjectionRequest_20270101)
	if err == nil {
		if obj.HostmapDataProjectionRequest_20270101 != nil && obj.HostmapDataProjectionRequest_20270101.UnparsedObject == nil {
			jsonHostmapDataProjectionRequest_20270101, _ := datadog.Marshal(obj.HostmapDataProjectionRequest_20270101)
			if string(jsonHostmapDataProjectionRequest_20270101) == "{}" { // empty struct
				obj.HostmapDataProjectionRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HostmapDataProjectionRequest_20270101 = nil
		}
	} else {
		obj.HostmapDataProjectionRequest_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.MetricHostmapRequests_20270101 = nil
		obj.HostmapInfrastructureRequest_20270101 = nil
		obj.HostmapDataProjectionRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj HostMapWidgetDefinitionRequests) MarshalJSON() ([]byte, error) {
	if obj.MetricHostmapRequests_20270101 != nil {
		return datadog.Marshal(&obj.MetricHostmapRequests_20270101)
	}

	if obj.HostmapInfrastructureRequest_20270101 != nil {
		return datadog.Marshal(&obj.HostmapInfrastructureRequest_20270101)
	}

	if obj.HostmapDataProjectionRequest_20270101 != nil {
		return datadog.Marshal(&obj.HostmapDataProjectionRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *HostMapWidgetDefinitionRequests) GetActualInstance() interface{} {
	if obj.MetricHostmapRequests_20270101 != nil {
		return obj.MetricHostmapRequests_20270101
	}

	if obj.HostmapInfrastructureRequest_20270101 != nil {
		return obj.HostmapInfrastructureRequest_20270101
	}

	if obj.HostmapDataProjectionRequest_20270101 != nil {
		return obj.HostmapDataProjectionRequest_20270101
	}

	// all schemas are nil
	return nil
}
