// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunComparisonType Type of the GPU benchmark run comparison resource.
type GpuBenchmarkRunComparisonType string

// List of GpuBenchmarkRunComparisonType.
const (
	GPUBENCHMARKRUNCOMPARISONTYPE_GPU_BENCHMARK_RUN_COMPARISONS GpuBenchmarkRunComparisonType = "gpu_benchmark_run_comparisons"
)

var allowedGpuBenchmarkRunComparisonTypeEnumValues = []GpuBenchmarkRunComparisonType{
	GPUBENCHMARKRUNCOMPARISONTYPE_GPU_BENCHMARK_RUN_COMPARISONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkRunComparisonType) GetAllowedValues() []GpuBenchmarkRunComparisonType {
	return allowedGpuBenchmarkRunComparisonTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkRunComparisonType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkRunComparisonType(value)
	return nil
}

// NewGpuBenchmarkRunComparisonTypeFromValue returns a pointer to a valid GpuBenchmarkRunComparisonType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkRunComparisonTypeFromValue(v string) (*GpuBenchmarkRunComparisonType, error) {
	ev := GpuBenchmarkRunComparisonType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkRunComparisonType: valid values are %v", v, allowedGpuBenchmarkRunComparisonTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkRunComparisonType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkRunComparisonTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkRunComparisonType value.
func (v GpuBenchmarkRunComparisonType) Ptr() *GpuBenchmarkRunComparisonType {
	return &v
}
