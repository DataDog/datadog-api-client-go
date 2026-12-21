// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceEngineType The database engine. `mssql` covers Microsoft SQL Server, Azure SQL Database, and Azure SQL Managed Instance, and requires Worker version 2.27 or later.
type ObservabilityPipelineDatabaseSourceEngineType string

// List of ObservabilityPipelineDatabaseSourceEngineType.
const (
	OBSERVABILITYPIPELINEDATABASESOURCEENGINETYPE_MYSQL ObservabilityPipelineDatabaseSourceEngineType = "mysql"
	OBSERVABILITYPIPELINEDATABASESOURCEENGINETYPE_MSSQL ObservabilityPipelineDatabaseSourceEngineType = "mssql"
)

var allowedObservabilityPipelineDatabaseSourceEngineTypeEnumValues = []ObservabilityPipelineDatabaseSourceEngineType{
	OBSERVABILITYPIPELINEDATABASESOURCEENGINETYPE_MYSQL,
	OBSERVABILITYPIPELINEDATABASESOURCEENGINETYPE_MSSQL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineDatabaseSourceEngineType) GetAllowedValues() []ObservabilityPipelineDatabaseSourceEngineType {
	return allowedObservabilityPipelineDatabaseSourceEngineTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineDatabaseSourceEngineType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineDatabaseSourceEngineType(value)
	return nil
}

// NewObservabilityPipelineDatabaseSourceEngineTypeFromValue returns a pointer to a valid ObservabilityPipelineDatabaseSourceEngineType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineDatabaseSourceEngineTypeFromValue(v string) (*ObservabilityPipelineDatabaseSourceEngineType, error) {
	ev := ObservabilityPipelineDatabaseSourceEngineType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineDatabaseSourceEngineType: valid values are %v", v, allowedObservabilityPipelineDatabaseSourceEngineTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineDatabaseSourceEngineType) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineDatabaseSourceEngineTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineDatabaseSourceEngineType value.
func (v ObservabilityPipelineDatabaseSourceEngineType) Ptr() *ObservabilityPipelineDatabaseSourceEngineType {
	return &v
}
