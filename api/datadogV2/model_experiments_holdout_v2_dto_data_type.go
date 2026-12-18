// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutV2DTODataType Holdouts resource type.
type ExperimentsHoldoutV2DTODataType string

// List of ExperimentsHoldoutV2DTODataType.
const (
	EXPERIMENTSHOLDOUTV2DTODATATYPE_HOLDOUTS ExperimentsHoldoutV2DTODataType = "holdouts"
)

var allowedExperimentsHoldoutV2DTODataTypeEnumValues = []ExperimentsHoldoutV2DTODataType{
	EXPERIMENTSHOLDOUTV2DTODATATYPE_HOLDOUTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutV2DTODataType) GetAllowedValues() []ExperimentsHoldoutV2DTODataType {
	return allowedExperimentsHoldoutV2DTODataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutV2DTODataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutV2DTODataType(value)
	return nil
}

// NewExperimentsHoldoutV2DTODataTypeFromValue returns a pointer to a valid ExperimentsHoldoutV2DTODataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutV2DTODataTypeFromValue(v string) (*ExperimentsHoldoutV2DTODataType, error) {
	ev := ExperimentsHoldoutV2DTODataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutV2DTODataType: valid values are %v", v, allowedExperimentsHoldoutV2DTODataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutV2DTODataType) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutV2DTODataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutV2DTODataType value.
func (v ExperimentsHoldoutV2DTODataType) Ptr() *ExperimentsHoldoutV2DTODataType {
	return &v
}
