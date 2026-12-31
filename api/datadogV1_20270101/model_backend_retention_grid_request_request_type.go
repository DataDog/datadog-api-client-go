// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BackendRetentionGridRequestRequestType Request type discriminator.
type BackendRetentionGridRequestRequestType string

// List of BackendRetentionGridRequestRequestType.
const (
	BACKENDRETENTIONGRIDREQUESTREQUESTTYPE_RETENTION_GRID BackendRetentionGridRequestRequestType = "retention_grid"
)

var allowedBackendRetentionGridRequestRequestTypeEnumValues = []BackendRetentionGridRequestRequestType{
	BACKENDRETENTIONGRIDREQUESTREQUESTTYPE_RETENTION_GRID,
}

// GetAllowedValues reeturns the list of possible values.
func (v *BackendRetentionGridRequestRequestType) GetAllowedValues() []BackendRetentionGridRequestRequestType {
	return allowedBackendRetentionGridRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BackendRetentionGridRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BackendRetentionGridRequestRequestType(value)
	return nil
}

// NewBackendRetentionGridRequestRequestTypeFromValue returns a pointer to a valid BackendRetentionGridRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBackendRetentionGridRequestRequestTypeFromValue(v string) (*BackendRetentionGridRequestRequestType, error) {
	ev := BackendRetentionGridRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BackendRetentionGridRequestRequestType: valid values are %v", v, allowedBackendRetentionGridRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BackendRetentionGridRequestRequestType) IsValid() bool {
	for _, existing := range allowedBackendRetentionGridRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BackendRetentionGridRequestRequestType value.
func (v BackendRetentionGridRequestRequestType) Ptr() *BackendRetentionGridRequestRequestType {
	return &v
}
