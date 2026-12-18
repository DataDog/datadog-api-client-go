// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsExperimentHoldoutOrderV2DTODataType Experiment holdout order resource type.
type ExperimentsExperimentHoldoutOrderV2DTODataType string

// List of ExperimentsExperimentHoldoutOrderV2DTODataType.
const (
	EXPERIMENTSEXPERIMENTHOLDOUTORDERV2DTODATATYPE_EXPERIMENT_HOLDOUT_ORDERS ExperimentsExperimentHoldoutOrderV2DTODataType = "experiment-holdout-orders"
)

var allowedExperimentsExperimentHoldoutOrderV2DTODataTypeEnumValues = []ExperimentsExperimentHoldoutOrderV2DTODataType{
	EXPERIMENTSEXPERIMENTHOLDOUTORDERV2DTODATATYPE_EXPERIMENT_HOLDOUT_ORDERS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsExperimentHoldoutOrderV2DTODataType) GetAllowedValues() []ExperimentsExperimentHoldoutOrderV2DTODataType {
	return allowedExperimentsExperimentHoldoutOrderV2DTODataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsExperimentHoldoutOrderV2DTODataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsExperimentHoldoutOrderV2DTODataType(value)
	return nil
}

// NewExperimentsExperimentHoldoutOrderV2DTODataTypeFromValue returns a pointer to a valid ExperimentsExperimentHoldoutOrderV2DTODataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsExperimentHoldoutOrderV2DTODataTypeFromValue(v string) (*ExperimentsExperimentHoldoutOrderV2DTODataType, error) {
	ev := ExperimentsExperimentHoldoutOrderV2DTODataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsExperimentHoldoutOrderV2DTODataType: valid values are %v", v, allowedExperimentsExperimentHoldoutOrderV2DTODataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsExperimentHoldoutOrderV2DTODataType) IsValid() bool {
	for _, existing := range allowedExperimentsExperimentHoldoutOrderV2DTODataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsExperimentHoldoutOrderV2DTODataType value.
func (v ExperimentsExperimentHoldoutOrderV2DTODataType) Ptr() *ExperimentsExperimentHoldoutOrderV2DTODataType {
	return &v
}
