// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ContainerView - The set of resource kinds that can be surfaced in the container orchestration widgets.
// It doesn't include image-centric views from the Live Processes product yet.
type ContainerView struct {
	OrchestrationView_20270101 *OrchestrationView
	ContainerViewEnum_20270101 *ContainerViewEnum

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OrchestrationView_20270101AsContainerView is a convenience function that returns OrchestrationView wrapped in ContainerView.
func OrchestrationView_20270101AsContainerView(v *OrchestrationView) ContainerView {
	return ContainerView{OrchestrationView_20270101: v}
}

// ContainerViewEnum_20270101AsContainerView is a convenience function that returns ContainerViewEnum wrapped in ContainerView.
func ContainerViewEnum_20270101AsContainerView(v *ContainerViewEnum) ContainerView {
	return ContainerView{ContainerViewEnum_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ContainerView) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OrchestrationView_20270101
	err = datadog.Unmarshal(data, &obj.OrchestrationView_20270101)
	if err == nil {
		if obj.OrchestrationView_20270101 != nil {
			jsonOrchestrationView_20270101, _ := datadog.Marshal(obj.OrchestrationView_20270101)
			if string(jsonOrchestrationView_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.OrchestrationView_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.OrchestrationView_20270101 = nil
		}
	} else {
		obj.OrchestrationView_20270101 = nil
	}

	// try to unmarshal data into ContainerViewEnum_20270101
	err = datadog.Unmarshal(data, &obj.ContainerViewEnum_20270101)
	if err == nil {
		if obj.ContainerViewEnum_20270101 != nil {
			jsonContainerViewEnum_20270101, _ := datadog.Marshal(obj.ContainerViewEnum_20270101)
			if string(jsonContainerViewEnum_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.ContainerViewEnum_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ContainerViewEnum_20270101 = nil
		}
	} else {
		obj.ContainerViewEnum_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OrchestrationView_20270101 = nil
		obj.ContainerViewEnum_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ContainerView) MarshalJSON() ([]byte, error) {
	if obj.OrchestrationView_20270101 != nil {
		return datadog.Marshal(&obj.OrchestrationView_20270101)
	}

	if obj.ContainerViewEnum_20270101 != nil {
		return datadog.Marshal(&obj.ContainerViewEnum_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ContainerView) GetActualInstance() interface{} {
	if obj.OrchestrationView_20270101 != nil {
		return obj.OrchestrationView_20270101
	}

	if obj.ContainerViewEnum_20270101 != nil {
		return obj.ContainerViewEnum_20270101
	}

	// all schemas are nil
	return nil
}
