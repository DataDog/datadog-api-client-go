// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderType The JSON:API resource type for notebook folders.
type FolderType string

// List of FolderType.
const (
	FOLDERTYPE_FOLDERS FolderType = "folders"
)

var allowedFolderTypeEnumValues = []FolderType{
	FOLDERTYPE_FOLDERS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FolderType) GetAllowedValues() []FolderType {
	return allowedFolderTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FolderType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FolderType(value)
	return nil
}

// NewFolderTypeFromValue returns a pointer to a valid FolderType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFolderTypeFromValue(v string) (*FolderType, error) {
	ev := FolderType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FolderType: valid values are %v", v, allowedFolderTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FolderType) IsValid() bool {
	for _, existing := range allowedFolderTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FolderType value.
func (v FolderType) Ptr() *FolderType {
	return &v
}
