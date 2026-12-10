// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConnectionTestType Type of the GPU benchmark connection test resource.
type GpuBenchmarkConnectionTestType string

// List of GpuBenchmarkConnectionTestType.
const (
	GPUBENCHMARKCONNECTIONTESTTYPE_GPU_BENCHMARK_CONNECTION_TESTS GpuBenchmarkConnectionTestType = "gpu_benchmark_connection_tests"
)

var allowedGpuBenchmarkConnectionTestTypeEnumValues = []GpuBenchmarkConnectionTestType{
	GPUBENCHMARKCONNECTIONTESTTYPE_GPU_BENCHMARK_CONNECTION_TESTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkConnectionTestType) GetAllowedValues() []GpuBenchmarkConnectionTestType {
	return allowedGpuBenchmarkConnectionTestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkConnectionTestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkConnectionTestType(value)
	return nil
}

// NewGpuBenchmarkConnectionTestTypeFromValue returns a pointer to a valid GpuBenchmarkConnectionTestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkConnectionTestTypeFromValue(v string) (*GpuBenchmarkConnectionTestType, error) {
	ev := GpuBenchmarkConnectionTestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkConnectionTestType: valid values are %v", v, allowedGpuBenchmarkConnectionTestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkConnectionTestType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkConnectionTestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkConnectionTestType value.
func (v GpuBenchmarkConnectionTestType) Ptr() *GpuBenchmarkConnectionTestType {
	return &v
}
