// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutResultsRefreshV2DTODataType Holdout results refresh resource type.
type ExperimentsHoldoutResultsRefreshV2DTODataType string

// List of ExperimentsHoldoutResultsRefreshV2DTODataType.
const (
	EXPERIMENTSHOLDOUTRESULTSREFRESHV2DTODATATYPE_HOLDOUT_RESULTS_REFRESH ExperimentsHoldoutResultsRefreshV2DTODataType = "holdout-results-refresh"
)

var allowedExperimentsHoldoutResultsRefreshV2DTODataTypeEnumValues = []ExperimentsHoldoutResultsRefreshV2DTODataType{
	EXPERIMENTSHOLDOUTRESULTSREFRESHV2DTODATATYPE_HOLDOUT_RESULTS_REFRESH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutResultsRefreshV2DTODataType) GetAllowedValues() []ExperimentsHoldoutResultsRefreshV2DTODataType {
	return allowedExperimentsHoldoutResultsRefreshV2DTODataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutResultsRefreshV2DTODataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutResultsRefreshV2DTODataType(value)
	return nil
}

// NewExperimentsHoldoutResultsRefreshV2DTODataTypeFromValue returns a pointer to a valid ExperimentsHoldoutResultsRefreshV2DTODataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutResultsRefreshV2DTODataTypeFromValue(v string) (*ExperimentsHoldoutResultsRefreshV2DTODataType, error) {
	ev := ExperimentsHoldoutResultsRefreshV2DTODataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutResultsRefreshV2DTODataType: valid values are %v", v, allowedExperimentsHoldoutResultsRefreshV2DTODataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutResultsRefreshV2DTODataType) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutResultsRefreshV2DTODataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutResultsRefreshV2DTODataType value.
func (v ExperimentsHoldoutResultsRefreshV2DTODataType) Ptr() *ExperimentsHoldoutResultsRefreshV2DTODataType {
	return &v
}
