// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderItemResourceIdentifier - A notebook or nested folder resource identifier.
type FolderItemResourceIdentifier struct {
	FolderNotebookResourceIdentifier *FolderNotebookResourceIdentifier
	FolderResourceIdentifier         *FolderResourceIdentifier

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FolderNotebookResourceIdentifierAsFolderItemResourceIdentifier is a convenience function that returns FolderNotebookResourceIdentifier wrapped in FolderItemResourceIdentifier.
func FolderNotebookResourceIdentifierAsFolderItemResourceIdentifier(v *FolderNotebookResourceIdentifier) FolderItemResourceIdentifier {
	return FolderItemResourceIdentifier{FolderNotebookResourceIdentifier: v}
}

// FolderResourceIdentifierAsFolderItemResourceIdentifier is a convenience function that returns FolderResourceIdentifier wrapped in FolderItemResourceIdentifier.
func FolderResourceIdentifierAsFolderItemResourceIdentifier(v *FolderResourceIdentifier) FolderItemResourceIdentifier {
	return FolderItemResourceIdentifier{FolderResourceIdentifier: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FolderItemResourceIdentifier) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FolderNotebookResourceIdentifier
	err = datadog.Unmarshal(data, &obj.FolderNotebookResourceIdentifier)
	if err == nil {
		if obj.FolderNotebookResourceIdentifier != nil && obj.FolderNotebookResourceIdentifier.UnparsedObject == nil {
			jsonFolderNotebookResourceIdentifier, _ := datadog.Marshal(obj.FolderNotebookResourceIdentifier)
			if string(jsonFolderNotebookResourceIdentifier) == "{}" { // empty struct
				obj.FolderNotebookResourceIdentifier = nil
			} else {
				match++
			}
		} else {
			obj.FolderNotebookResourceIdentifier = nil
		}
	} else {
		obj.FolderNotebookResourceIdentifier = nil
	}

	// try to unmarshal data into FolderResourceIdentifier
	err = datadog.Unmarshal(data, &obj.FolderResourceIdentifier)
	if err == nil {
		if obj.FolderResourceIdentifier != nil && obj.FolderResourceIdentifier.UnparsedObject == nil {
			jsonFolderResourceIdentifier, _ := datadog.Marshal(obj.FolderResourceIdentifier)
			if string(jsonFolderResourceIdentifier) == "{}" { // empty struct
				obj.FolderResourceIdentifier = nil
			} else {
				match++
			}
		} else {
			obj.FolderResourceIdentifier = nil
		}
	} else {
		obj.FolderResourceIdentifier = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FolderNotebookResourceIdentifier = nil
		obj.FolderResourceIdentifier = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FolderItemResourceIdentifier) MarshalJSON() ([]byte, error) {
	if obj.FolderNotebookResourceIdentifier != nil {
		return datadog.Marshal(&obj.FolderNotebookResourceIdentifier)
	}

	if obj.FolderResourceIdentifier != nil {
		return datadog.Marshal(&obj.FolderResourceIdentifier)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FolderItemResourceIdentifier) GetActualInstance() interface{} {
	if obj.FolderNotebookResourceIdentifier != nil {
		return obj.FolderNotebookResourceIdentifier
	}

	if obj.FolderResourceIdentifier != nil {
		return obj.FolderResourceIdentifier
	}

	// all schemas are nil
	return nil
}
