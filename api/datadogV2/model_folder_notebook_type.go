// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderNotebookType The JSON:API resource type for notebooks.
type FolderNotebookType string

// List of FolderNotebookType.
const (
	FOLDERNOTEBOOKTYPE_NOTEBOOKS FolderNotebookType = "notebooks"
)

var allowedFolderNotebookTypeEnumValues = []FolderNotebookType{
	FOLDERNOTEBOOKTYPE_NOTEBOOKS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FolderNotebookType) GetAllowedValues() []FolderNotebookType {
	return allowedFolderNotebookTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FolderNotebookType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FolderNotebookType(value)
	return nil
}

// NewFolderNotebookTypeFromValue returns a pointer to a valid FolderNotebookType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFolderNotebookTypeFromValue(v string) (*FolderNotebookType, error) {
	ev := FolderNotebookType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FolderNotebookType: valid values are %v", v, allowedFolderNotebookTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FolderNotebookType) IsValid() bool {
	for _, existing := range allowedFolderNotebookTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FolderNotebookType value.
func (v FolderNotebookType) Ptr() *FolderNotebookType {
	return &v
}
