// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepComparisonType Type of the GPU benchmark sweep comparison resource.
type GpuBenchmarkSweepComparisonType string

// List of GpuBenchmarkSweepComparisonType.
const (
	GPUBENCHMARKSWEEPCOMPARISONTYPE_GPU_BENCHMARK_SWEEP_COMPARISONS GpuBenchmarkSweepComparisonType = "gpu_benchmark_sweep_comparisons"
)

var allowedGpuBenchmarkSweepComparisonTypeEnumValues = []GpuBenchmarkSweepComparisonType{
	GPUBENCHMARKSWEEPCOMPARISONTYPE_GPU_BENCHMARK_SWEEP_COMPARISONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkSweepComparisonType) GetAllowedValues() []GpuBenchmarkSweepComparisonType {
	return allowedGpuBenchmarkSweepComparisonTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkSweepComparisonType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkSweepComparisonType(value)
	return nil
}

// NewGpuBenchmarkSweepComparisonTypeFromValue returns a pointer to a valid GpuBenchmarkSweepComparisonType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkSweepComparisonTypeFromValue(v string) (*GpuBenchmarkSweepComparisonType, error) {
	ev := GpuBenchmarkSweepComparisonType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkSweepComparisonType: valid values are %v", v, allowedGpuBenchmarkSweepComparisonTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkSweepComparisonType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkSweepComparisonTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkSweepComparisonType value.
func (v GpuBenchmarkSweepComparisonType) Ptr() *GpuBenchmarkSweepComparisonType {
	return &v
}
