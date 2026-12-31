// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ListStreamRequest - List Stream Request.
type ListStreamRequest struct {
	ListStreamWidgetRequest_20270101 *ListStreamWidgetRequest
	IssueStreamRequest_20270101      *IssueStreamRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ListStreamWidgetRequest_20270101AsListStreamRequest is a convenience function that returns ListStreamWidgetRequest wrapped in ListStreamRequest.
func ListStreamWidgetRequest_20270101AsListStreamRequest(v *ListStreamWidgetRequest) ListStreamRequest {
	return ListStreamRequest{ListStreamWidgetRequest_20270101: v}
}

// IssueStreamRequest_20270101AsListStreamRequest is a convenience function that returns IssueStreamRequest wrapped in ListStreamRequest.
func IssueStreamRequest_20270101AsListStreamRequest(v *IssueStreamRequest) ListStreamRequest {
	return ListStreamRequest{IssueStreamRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ListStreamRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ListStreamWidgetRequest_20270101
	err = datadog.Unmarshal(data, &obj.ListStreamWidgetRequest_20270101)
	if err == nil {
		if obj.ListStreamWidgetRequest_20270101 != nil && obj.ListStreamWidgetRequest_20270101.UnparsedObject == nil {
			jsonListStreamWidgetRequest_20270101, _ := datadog.Marshal(obj.ListStreamWidgetRequest_20270101)
			if string(jsonListStreamWidgetRequest_20270101) == "{}" { // empty struct
				obj.ListStreamWidgetRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ListStreamWidgetRequest_20270101 = nil
		}
	} else {
		obj.ListStreamWidgetRequest_20270101 = nil
	}

	// try to unmarshal data into IssueStreamRequest_20270101
	err = datadog.Unmarshal(data, &obj.IssueStreamRequest_20270101)
	if err == nil {
		if obj.IssueStreamRequest_20270101 != nil && obj.IssueStreamRequest_20270101.UnparsedObject == nil {
			jsonIssueStreamRequest_20270101, _ := datadog.Marshal(obj.IssueStreamRequest_20270101)
			if string(jsonIssueStreamRequest_20270101) == "{}" { // empty struct
				obj.IssueStreamRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.IssueStreamRequest_20270101 = nil
		}
	} else {
		obj.IssueStreamRequest_20270101 = nil
	}

	if match > 1 {
		// more than one variant matched, so tell them apart by the items of the arrays they hold
		if obj.ListStreamWidgetRequest_20270101 != nil {
			allColumnsUnparsed := len(obj.ListStreamWidgetRequest_20270101.Columns) > 0
			for _, item := range obj.ListStreamWidgetRequest_20270101.Columns {
				if item.UnparsedObject == nil {
					allColumnsUnparsed = false
					break
				}
			}
			if allColumnsUnparsed {
				obj.ListStreamWidgetRequest_20270101 = nil
				match--
			}
		}
		if obj.IssueStreamRequest_20270101 != nil {
			allColumnsUnparsed := len(obj.IssueStreamRequest_20270101.Columns) > 0
			for _, item := range obj.IssueStreamRequest_20270101.Columns {
				if item.UnparsedObject == nil {
					allColumnsUnparsed = false
					break
				}
			}
			if allColumnsUnparsed {
				obj.IssueStreamRequest_20270101 = nil
				match--
			}
		}
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ListStreamWidgetRequest_20270101 = nil
		obj.IssueStreamRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ListStreamRequest) MarshalJSON() ([]byte, error) {
	if obj.ListStreamWidgetRequest_20270101 != nil {
		return datadog.Marshal(&obj.ListStreamWidgetRequest_20270101)
	}

	if obj.IssueStreamRequest_20270101 != nil {
		return datadog.Marshal(&obj.IssueStreamRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ListStreamRequest) GetActualInstance() interface{} {
	if obj.ListStreamWidgetRequest_20270101 != nil {
		return obj.ListStreamWidgetRequest_20270101
	}

	if obj.IssueStreamRequest_20270101 != nil {
		return obj.IssueStreamRequest_20270101
	}

	// all schemas are nil
	return nil
}
