// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkScenarioContext Context length of the replayed traces. Use `256k` for endpoints with a context window of about 256k tokens.
type GpuBenchmarkScenarioContext string

// List of GpuBenchmarkScenarioContext.
const (
	GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_1M   GpuBenchmarkScenarioContext = "1m"
	GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_256K GpuBenchmarkScenarioContext = "256k"
)

var allowedGpuBenchmarkScenarioContextEnumValues = []GpuBenchmarkScenarioContext{
	GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_1M,
	GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_256K,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkScenarioContext) GetAllowedValues() []GpuBenchmarkScenarioContext {
	return allowedGpuBenchmarkScenarioContextEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkScenarioContext) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkScenarioContext(value)
	return nil
}

// NewGpuBenchmarkScenarioContextFromValue returns a pointer to a valid GpuBenchmarkScenarioContext
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkScenarioContextFromValue(v string) (*GpuBenchmarkScenarioContext, error) {
	ev := GpuBenchmarkScenarioContext(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkScenarioContext: valid values are %v", v, allowedGpuBenchmarkScenarioContextEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkScenarioContext) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkScenarioContextEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkScenarioContext value.
func (v GpuBenchmarkScenarioContext) Ptr() *GpuBenchmarkScenarioContext {
	return &v
}
