// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderInclude Related resources to include in a notebook folder response.
type FolderInclude string

// List of FolderInclude.
const (
	FOLDERINCLUDE_ITEMS FolderInclude = "items"
)

var allowedFolderIncludeEnumValues = []FolderInclude{
	FOLDERINCLUDE_ITEMS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FolderInclude) GetAllowedValues() []FolderInclude {
	return allowedFolderIncludeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FolderInclude) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FolderInclude(value)
	return nil
}

// NewFolderIncludeFromValue returns a pointer to a valid FolderInclude
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFolderIncludeFromValue(v string) (*FolderInclude, error) {
	ev := FolderInclude(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FolderInclude: valid values are %v", v, allowedFolderIncludeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FolderInclude) IsValid() bool {
	for _, existing := range allowedFolderIncludeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FolderInclude value.
func (v FolderInclude) Ptr() *FolderInclude {
	return &v
}
