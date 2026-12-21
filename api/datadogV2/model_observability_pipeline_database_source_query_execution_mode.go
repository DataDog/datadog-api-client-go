// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceQueryExecutionMode The execution mode.
// - `batch`: Runs the same query on each execution and returns all results. Ignores end-to-end acknowledgments.
// - `incremental`: Runs a parameterized query that returns only rows past a stored checkpoint. The query must include a placeholder for the checkpoint value (`?` for MySQL, `@P1` for Microsoft SQL Server) and an `ORDER BY` clause on `column`.
type ObservabilityPipelineDatabaseSourceQueryExecutionMode string

// List of ObservabilityPipelineDatabaseSourceQueryExecutionMode.
const (
	OBSERVABILITYPIPELINEDATABASESOURCEQUERYEXECUTIONMODE_BATCH       ObservabilityPipelineDatabaseSourceQueryExecutionMode = "batch"
	OBSERVABILITYPIPELINEDATABASESOURCEQUERYEXECUTIONMODE_INCREMENTAL ObservabilityPipelineDatabaseSourceQueryExecutionMode = "incremental"
)

var allowedObservabilityPipelineDatabaseSourceQueryExecutionModeEnumValues = []ObservabilityPipelineDatabaseSourceQueryExecutionMode{
	OBSERVABILITYPIPELINEDATABASESOURCEQUERYEXECUTIONMODE_BATCH,
	OBSERVABILITYPIPELINEDATABASESOURCEQUERYEXECUTIONMODE_INCREMENTAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineDatabaseSourceQueryExecutionMode) GetAllowedValues() []ObservabilityPipelineDatabaseSourceQueryExecutionMode {
	return allowedObservabilityPipelineDatabaseSourceQueryExecutionModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineDatabaseSourceQueryExecutionMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineDatabaseSourceQueryExecutionMode(value)
	return nil
}

// NewObservabilityPipelineDatabaseSourceQueryExecutionModeFromValue returns a pointer to a valid ObservabilityPipelineDatabaseSourceQueryExecutionMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineDatabaseSourceQueryExecutionModeFromValue(v string) (*ObservabilityPipelineDatabaseSourceQueryExecutionMode, error) {
	ev := ObservabilityPipelineDatabaseSourceQueryExecutionMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineDatabaseSourceQueryExecutionMode: valid values are %v", v, allowedObservabilityPipelineDatabaseSourceQueryExecutionModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineDatabaseSourceQueryExecutionMode) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineDatabaseSourceQueryExecutionModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineDatabaseSourceQueryExecutionMode value.
func (v ObservabilityPipelineDatabaseSourceQueryExecutionMode) Ptr() *ObservabilityPipelineDatabaseSourceQueryExecutionMode {
	return &v
}
