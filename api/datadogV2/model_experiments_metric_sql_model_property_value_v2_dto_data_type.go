// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsMetricSQLModelPropertyValueV2DTODataType Metric SQL model property values resource type.
type ExperimentsMetricSQLModelPropertyValueV2DTODataType string

// List of ExperimentsMetricSQLModelPropertyValueV2DTODataType.
const (
	EXPERIMENTSMETRICSQLMODELPROPERTYVALUEV2DTODATATYPE_METRIC_SQL_MODEL_PROPERTY_VALUES ExperimentsMetricSQLModelPropertyValueV2DTODataType = "metric-sql-model-property-values"
)

var allowedExperimentsMetricSQLModelPropertyValueV2DTODataTypeEnumValues = []ExperimentsMetricSQLModelPropertyValueV2DTODataType{
	EXPERIMENTSMETRICSQLMODELPROPERTYVALUEV2DTODATATYPE_METRIC_SQL_MODEL_PROPERTY_VALUES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsMetricSQLModelPropertyValueV2DTODataType) GetAllowedValues() []ExperimentsMetricSQLModelPropertyValueV2DTODataType {
	return allowedExperimentsMetricSQLModelPropertyValueV2DTODataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsMetricSQLModelPropertyValueV2DTODataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsMetricSQLModelPropertyValueV2DTODataType(value)
	return nil
}

// NewExperimentsMetricSQLModelPropertyValueV2DTODataTypeFromValue returns a pointer to a valid ExperimentsMetricSQLModelPropertyValueV2DTODataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsMetricSQLModelPropertyValueV2DTODataTypeFromValue(v string) (*ExperimentsMetricSQLModelPropertyValueV2DTODataType, error) {
	ev := ExperimentsMetricSQLModelPropertyValueV2DTODataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsMetricSQLModelPropertyValueV2DTODataType: valid values are %v", v, allowedExperimentsMetricSQLModelPropertyValueV2DTODataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsMetricSQLModelPropertyValueV2DTODataType) IsValid() bool {
	for _, existing := range allowedExperimentsMetricSQLModelPropertyValueV2DTODataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsMetricSQLModelPropertyValueV2DTODataType value.
func (v ExperimentsMetricSQLModelPropertyValueV2DTODataType) Ptr() *ExperimentsMetricSQLModelPropertyValueV2DTODataType {
	return &v
}
