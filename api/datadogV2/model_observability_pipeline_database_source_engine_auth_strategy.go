// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceEngineAuthStrategy The authentication strategy.
// - `sql`: SQL Server authentication, with `User ID` and `Password` in the connection string.
// - `entra_id`: Microsoft Entra ID authentication with `credential`. The connection string must not contain `User ID` or `Password`.
type ObservabilityPipelineDatabaseSourceEngineAuthStrategy string

// List of ObservabilityPipelineDatabaseSourceEngineAuthStrategy.
const (
	OBSERVABILITYPIPELINEDATABASESOURCEENGINEAUTHSTRATEGY_SQL      ObservabilityPipelineDatabaseSourceEngineAuthStrategy = "sql"
	OBSERVABILITYPIPELINEDATABASESOURCEENGINEAUTHSTRATEGY_ENTRA_ID ObservabilityPipelineDatabaseSourceEngineAuthStrategy = "entra_id"
)

var allowedObservabilityPipelineDatabaseSourceEngineAuthStrategyEnumValues = []ObservabilityPipelineDatabaseSourceEngineAuthStrategy{
	OBSERVABILITYPIPELINEDATABASESOURCEENGINEAUTHSTRATEGY_SQL,
	OBSERVABILITYPIPELINEDATABASESOURCEENGINEAUTHSTRATEGY_ENTRA_ID,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineDatabaseSourceEngineAuthStrategy) GetAllowedValues() []ObservabilityPipelineDatabaseSourceEngineAuthStrategy {
	return allowedObservabilityPipelineDatabaseSourceEngineAuthStrategyEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineDatabaseSourceEngineAuthStrategy) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineDatabaseSourceEngineAuthStrategy(value)
	return nil
}

// NewObservabilityPipelineDatabaseSourceEngineAuthStrategyFromValue returns a pointer to a valid ObservabilityPipelineDatabaseSourceEngineAuthStrategy
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineDatabaseSourceEngineAuthStrategyFromValue(v string) (*ObservabilityPipelineDatabaseSourceEngineAuthStrategy, error) {
	ev := ObservabilityPipelineDatabaseSourceEngineAuthStrategy(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineDatabaseSourceEngineAuthStrategy: valid values are %v", v, allowedObservabilityPipelineDatabaseSourceEngineAuthStrategyEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineDatabaseSourceEngineAuthStrategy) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineDatabaseSourceEngineAuthStrategyEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineDatabaseSourceEngineAuthStrategy value.
func (v ObservabilityPipelineDatabaseSourceEngineAuthStrategy) Ptr() *ObservabilityPipelineDatabaseSourceEngineAuthStrategy {
	return &v
}
