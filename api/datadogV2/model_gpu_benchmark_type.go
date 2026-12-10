// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkType Type of the GPU benchmark resource.
type GpuBenchmarkType string

// List of GpuBenchmarkType.
const (
	GPUBENCHMARKTYPE_GPU_BENCHMARKS GpuBenchmarkType = "gpu_benchmarks"
)

var allowedGpuBenchmarkTypeEnumValues = []GpuBenchmarkType{
	GPUBENCHMARKTYPE_GPU_BENCHMARKS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkType) GetAllowedValues() []GpuBenchmarkType {
	return allowedGpuBenchmarkTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkType(value)
	return nil
}

// NewGpuBenchmarkTypeFromValue returns a pointer to a valid GpuBenchmarkType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkTypeFromValue(v string) (*GpuBenchmarkType, error) {
	ev := GpuBenchmarkType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkType: valid values are %v", v, allowedGpuBenchmarkTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkType value.
func (v GpuBenchmarkType) Ptr() *GpuBenchmarkType {
	return &v
}
