// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkScenarioName A named AIPerf scenario. `agentx` replays the AgentX traces published by SemiAnalysis: coding agent sessions, with their timing.
type GpuBenchmarkScenarioName string

// List of GpuBenchmarkScenarioName.
const (
	GPUBENCHMARKSCENARIONAME_AGENTX GpuBenchmarkScenarioName = "agentx"
)

var allowedGpuBenchmarkScenarioNameEnumValues = []GpuBenchmarkScenarioName{
	GPUBENCHMARKSCENARIONAME_AGENTX,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkScenarioName) GetAllowedValues() []GpuBenchmarkScenarioName {
	return allowedGpuBenchmarkScenarioNameEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkScenarioName) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkScenarioName(value)
	return nil
}

// NewGpuBenchmarkScenarioNameFromValue returns a pointer to a valid GpuBenchmarkScenarioName
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkScenarioNameFromValue(v string) (*GpuBenchmarkScenarioName, error) {
	ev := GpuBenchmarkScenarioName(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkScenarioName: valid values are %v", v, allowedGpuBenchmarkScenarioNameEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkScenarioName) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkScenarioNameEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkScenarioName value.
func (v GpuBenchmarkScenarioName) Ptr() *GpuBenchmarkScenarioName {
	return &v
}
