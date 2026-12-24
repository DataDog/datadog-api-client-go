// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapWidgetDefinitionRequests - Topology request or list of custom topology requests to display in the widget.
type TopologyMapWidgetDefinitionRequests struct {
	ServiceMapTopologyRequestList_20270101               *ServiceMapTopologyRequestList
	DataStreamsTopologyRequestList_20270101              *DataStreamsTopologyRequestList
	NetworkPathTopologyRequestList_20270101              *NetworkPathTopologyRequestList
	DataObservabilityLineageTopologyRequestList_20270101 *DataObservabilityLineageTopologyRequestList
	CustomTopologyMapTileDefRequestList_20270101         *CustomTopologyMapTileDefRequestList

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ServiceMapTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests is a convenience function that returns ServiceMapTopologyRequestList wrapped in TopologyMapWidgetDefinitionRequests.
func ServiceMapTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests(v *ServiceMapTopologyRequestList) TopologyMapWidgetDefinitionRequests {
	return TopologyMapWidgetDefinitionRequests{ServiceMapTopologyRequestList_20270101: v}
}

// DataStreamsTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests is a convenience function that returns DataStreamsTopologyRequestList wrapped in TopologyMapWidgetDefinitionRequests.
func DataStreamsTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests(v *DataStreamsTopologyRequestList) TopologyMapWidgetDefinitionRequests {
	return TopologyMapWidgetDefinitionRequests{DataStreamsTopologyRequestList_20270101: v}
}

// NetworkPathTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests is a convenience function that returns NetworkPathTopologyRequestList wrapped in TopologyMapWidgetDefinitionRequests.
func NetworkPathTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests(v *NetworkPathTopologyRequestList) TopologyMapWidgetDefinitionRequests {
	return TopologyMapWidgetDefinitionRequests{NetworkPathTopologyRequestList_20270101: v}
}

// DataObservabilityLineageTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests is a convenience function that returns DataObservabilityLineageTopologyRequestList wrapped in TopologyMapWidgetDefinitionRequests.
func DataObservabilityLineageTopologyRequestList_20270101AsTopologyMapWidgetDefinitionRequests(v *DataObservabilityLineageTopologyRequestList) TopologyMapWidgetDefinitionRequests {
	return TopologyMapWidgetDefinitionRequests{DataObservabilityLineageTopologyRequestList_20270101: v}
}

// CustomTopologyMapTileDefRequestList_20270101AsTopologyMapWidgetDefinitionRequests is a convenience function that returns CustomTopologyMapTileDefRequestList wrapped in TopologyMapWidgetDefinitionRequests.
func CustomTopologyMapTileDefRequestList_20270101AsTopologyMapWidgetDefinitionRequests(v *CustomTopologyMapTileDefRequestList) TopologyMapWidgetDefinitionRequests {
	return TopologyMapWidgetDefinitionRequests{CustomTopologyMapTileDefRequestList_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TopologyMapWidgetDefinitionRequests) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ServiceMapTopologyRequestList_20270101
	err = datadog.Unmarshal(data, &obj.ServiceMapTopologyRequestList_20270101)
	if err == nil {
		if obj.ServiceMapTopologyRequestList_20270101 != nil {
			jsonServiceMapTopologyRequestList_20270101, _ := datadog.Marshal(obj.ServiceMapTopologyRequestList_20270101)
			if string(jsonServiceMapTopologyRequestList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.ServiceMapTopologyRequestList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ServiceMapTopologyRequestList_20270101 = nil
		}
	} else {
		obj.ServiceMapTopologyRequestList_20270101 = nil
	}

	// try to unmarshal data into DataStreamsTopologyRequestList_20270101
	err = datadog.Unmarshal(data, &obj.DataStreamsTopologyRequestList_20270101)
	if err == nil {
		if obj.DataStreamsTopologyRequestList_20270101 != nil {
			jsonDataStreamsTopologyRequestList_20270101, _ := datadog.Marshal(obj.DataStreamsTopologyRequestList_20270101)
			if string(jsonDataStreamsTopologyRequestList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.DataStreamsTopologyRequestList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DataStreamsTopologyRequestList_20270101 = nil
		}
	} else {
		obj.DataStreamsTopologyRequestList_20270101 = nil
	}

	// try to unmarshal data into NetworkPathTopologyRequestList_20270101
	err = datadog.Unmarshal(data, &obj.NetworkPathTopologyRequestList_20270101)
	if err == nil {
		if obj.NetworkPathTopologyRequestList_20270101 != nil {
			jsonNetworkPathTopologyRequestList_20270101, _ := datadog.Marshal(obj.NetworkPathTopologyRequestList_20270101)
			if string(jsonNetworkPathTopologyRequestList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.NetworkPathTopologyRequestList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.NetworkPathTopologyRequestList_20270101 = nil
		}
	} else {
		obj.NetworkPathTopologyRequestList_20270101 = nil
	}

	// try to unmarshal data into DataObservabilityLineageTopologyRequestList_20270101
	err = datadog.Unmarshal(data, &obj.DataObservabilityLineageTopologyRequestList_20270101)
	if err == nil {
		if obj.DataObservabilityLineageTopologyRequestList_20270101 != nil {
			jsonDataObservabilityLineageTopologyRequestList_20270101, _ := datadog.Marshal(obj.DataObservabilityLineageTopologyRequestList_20270101)
			if string(jsonDataObservabilityLineageTopologyRequestList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.DataObservabilityLineageTopologyRequestList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DataObservabilityLineageTopologyRequestList_20270101 = nil
		}
	} else {
		obj.DataObservabilityLineageTopologyRequestList_20270101 = nil
	}

	// try to unmarshal data into CustomTopologyMapTileDefRequestList_20270101
	err = datadog.Unmarshal(data, &obj.CustomTopologyMapTileDefRequestList_20270101)
	if err == nil {
		if obj.CustomTopologyMapTileDefRequestList_20270101 != nil {
			jsonCustomTopologyMapTileDefRequestList_20270101, _ := datadog.Marshal(obj.CustomTopologyMapTileDefRequestList_20270101)
			if string(jsonCustomTopologyMapTileDefRequestList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.CustomTopologyMapTileDefRequestList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CustomTopologyMapTileDefRequestList_20270101 = nil
		}
	} else {
		obj.CustomTopologyMapTileDefRequestList_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ServiceMapTopologyRequestList_20270101 = nil
		obj.DataStreamsTopologyRequestList_20270101 = nil
		obj.NetworkPathTopologyRequestList_20270101 = nil
		obj.DataObservabilityLineageTopologyRequestList_20270101 = nil
		obj.CustomTopologyMapTileDefRequestList_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TopologyMapWidgetDefinitionRequests) MarshalJSON() ([]byte, error) {
	if obj.ServiceMapTopologyRequestList_20270101 != nil {
		return datadog.Marshal(&obj.ServiceMapTopologyRequestList_20270101)
	}

	if obj.DataStreamsTopologyRequestList_20270101 != nil {
		return datadog.Marshal(&obj.DataStreamsTopologyRequestList_20270101)
	}

	if obj.NetworkPathTopologyRequestList_20270101 != nil {
		return datadog.Marshal(&obj.NetworkPathTopologyRequestList_20270101)
	}

	if obj.DataObservabilityLineageTopologyRequestList_20270101 != nil {
		return datadog.Marshal(&obj.DataObservabilityLineageTopologyRequestList_20270101)
	}

	if obj.CustomTopologyMapTileDefRequestList_20270101 != nil {
		return datadog.Marshal(&obj.CustomTopologyMapTileDefRequestList_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TopologyMapWidgetDefinitionRequests) GetActualInstance() interface{} {
	if obj.ServiceMapTopologyRequestList_20270101 != nil {
		return obj.ServiceMapTopologyRequestList_20270101
	}

	if obj.DataStreamsTopologyRequestList_20270101 != nil {
		return obj.DataStreamsTopologyRequestList_20270101
	}

	if obj.NetworkPathTopologyRequestList_20270101 != nil {
		return obj.NetworkPathTopologyRequestList_20270101
	}

	if obj.DataObservabilityLineageTopologyRequestList_20270101 != nil {
		return obj.DataObservabilityLineageTopologyRequestList_20270101
	}

	if obj.CustomTopologyMapTileDefRequestList_20270101 != nil {
		return obj.CustomTopologyMapTileDefRequestList_20270101
	}

	// all schemas are nil
	return nil
}
