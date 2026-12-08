// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderItemData - A notebook or nested folder contained directly in a notebook folder.
type FolderItemData struct {
	FolderNotebookData *FolderNotebookData
	FolderData         *FolderData

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FolderNotebookDataAsFolderItemData is a convenience function that returns FolderNotebookData wrapped in FolderItemData.
func FolderNotebookDataAsFolderItemData(v *FolderNotebookData) FolderItemData {
	return FolderItemData{FolderNotebookData: v}
}

// FolderDataAsFolderItemData is a convenience function that returns FolderData wrapped in FolderItemData.
func FolderDataAsFolderItemData(v *FolderData) FolderItemData {
	return FolderItemData{FolderData: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FolderItemData) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FolderNotebookData
	err = datadog.Unmarshal(data, &obj.FolderNotebookData)
	if err == nil {
		if obj.FolderNotebookData != nil && obj.FolderNotebookData.UnparsedObject == nil {
			jsonFolderNotebookData, _ := datadog.Marshal(obj.FolderNotebookData)
			if string(jsonFolderNotebookData) == "{}" { // empty struct
				obj.FolderNotebookData = nil
			} else {
				match++
			}
		} else {
			obj.FolderNotebookData = nil
		}
	} else {
		obj.FolderNotebookData = nil
	}

	// try to unmarshal data into FolderData
	err = datadog.Unmarshal(data, &obj.FolderData)
	if err == nil {
		if obj.FolderData != nil && obj.FolderData.UnparsedObject == nil {
			jsonFolderData, _ := datadog.Marshal(obj.FolderData)
			if string(jsonFolderData) == "{}" { // empty struct
				obj.FolderData = nil
			} else {
				match++
			}
		} else {
			obj.FolderData = nil
		}
	} else {
		obj.FolderData = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FolderNotebookData = nil
		obj.FolderData = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FolderItemData) MarshalJSON() ([]byte, error) {
	if obj.FolderNotebookData != nil {
		return datadog.Marshal(&obj.FolderNotebookData)
	}

	if obj.FolderData != nil {
		return datadog.Marshal(&obj.FolderData)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FolderItemData) GetActualInstance() interface{} {
	if obj.FolderNotebookData != nil {
		return obj.FolderNotebookData
	}

	if obj.FolderData != nil {
		return obj.FolderData
	}

	// all schemas are nil
	return nil
}
