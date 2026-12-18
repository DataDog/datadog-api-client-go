// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutVariantResultsV2DTODataType Holdout variant results resource type.
type ExperimentsHoldoutVariantResultsV2DTODataType string

// List of ExperimentsHoldoutVariantResultsV2DTODataType.
const (
	EXPERIMENTSHOLDOUTVARIANTRESULTSV2DTODATATYPE_HOLDOUT_VARIANT_RESULTS ExperimentsHoldoutVariantResultsV2DTODataType = "holdout-variant-results"
)

var allowedExperimentsHoldoutVariantResultsV2DTODataTypeEnumValues = []ExperimentsHoldoutVariantResultsV2DTODataType{
	EXPERIMENTSHOLDOUTVARIANTRESULTSV2DTODATATYPE_HOLDOUT_VARIANT_RESULTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutVariantResultsV2DTODataType) GetAllowedValues() []ExperimentsHoldoutVariantResultsV2DTODataType {
	return allowedExperimentsHoldoutVariantResultsV2DTODataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutVariantResultsV2DTODataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutVariantResultsV2DTODataType(value)
	return nil
}

// NewExperimentsHoldoutVariantResultsV2DTODataTypeFromValue returns a pointer to a valid ExperimentsHoldoutVariantResultsV2DTODataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutVariantResultsV2DTODataTypeFromValue(v string) (*ExperimentsHoldoutVariantResultsV2DTODataType, error) {
	ev := ExperimentsHoldoutVariantResultsV2DTODataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutVariantResultsV2DTODataType: valid values are %v", v, allowedExperimentsHoldoutVariantResultsV2DTODataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutVariantResultsV2DTODataType) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutVariantResultsV2DTODataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutVariantResultsV2DTODataType value.
func (v ExperimentsHoldoutVariantResultsV2DTODataType) Ptr() *ExperimentsHoldoutVariantResultsV2DTODataType {
	return &v
}
