// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunType Type of the GPU benchmark run resource.
type GpuBenchmarkRunType string

// List of GpuBenchmarkRunType.
const (
	GPUBENCHMARKRUNTYPE_GPU_BENCHMARK_RUNS GpuBenchmarkRunType = "gpu_benchmark_runs"
)

var allowedGpuBenchmarkRunTypeEnumValues = []GpuBenchmarkRunType{
	GPUBENCHMARKRUNTYPE_GPU_BENCHMARK_RUNS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkRunType) GetAllowedValues() []GpuBenchmarkRunType {
	return allowedGpuBenchmarkRunTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkRunType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkRunType(value)
	return nil
}

// NewGpuBenchmarkRunTypeFromValue returns a pointer to a valid GpuBenchmarkRunType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkRunTypeFromValue(v string) (*GpuBenchmarkRunType, error) {
	ev := GpuBenchmarkRunType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkRunType: valid values are %v", v, allowedGpuBenchmarkRunTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkRunType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkRunTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkRunType value.
func (v GpuBenchmarkRunType) Ptr() *GpuBenchmarkRunType {
	return &v
}
