// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepType Type of the GPU benchmark sweep resource.
type GpuBenchmarkSweepType string

// List of GpuBenchmarkSweepType.
const (
	GPUBENCHMARKSWEEPTYPE_GPU_BENCHMARK_SWEEPS GpuBenchmarkSweepType = "gpu_benchmark_sweeps"
)

var allowedGpuBenchmarkSweepTypeEnumValues = []GpuBenchmarkSweepType{
	GPUBENCHMARKSWEEPTYPE_GPU_BENCHMARK_SWEEPS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkSweepType) GetAllowedValues() []GpuBenchmarkSweepType {
	return allowedGpuBenchmarkSweepTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkSweepType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkSweepType(value)
	return nil
}

// NewGpuBenchmarkSweepTypeFromValue returns a pointer to a valid GpuBenchmarkSweepType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkSweepTypeFromValue(v string) (*GpuBenchmarkSweepType, error) {
	ev := GpuBenchmarkSweepType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkSweepType: valid values are %v", v, allowedGpuBenchmarkSweepTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkSweepType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkSweepTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkSweepType value.
func (v GpuBenchmarkSweepType) Ptr() *GpuBenchmarkSweepType {
	return &v
}
