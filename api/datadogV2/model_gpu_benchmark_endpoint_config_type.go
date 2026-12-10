// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkEndpointConfigType Declared endpoint configuration resource type.
type GpuBenchmarkEndpointConfigType string

// List of GpuBenchmarkEndpointConfigType.
const (
	GPUBENCHMARKENDPOINTCONFIGTYPE_GPU_BENCHMARK_ENDPOINT_CONFIGS GpuBenchmarkEndpointConfigType = "gpu_benchmark_endpoint_configs"
)

var allowedGpuBenchmarkEndpointConfigTypeEnumValues = []GpuBenchmarkEndpointConfigType{
	GPUBENCHMARKENDPOINTCONFIGTYPE_GPU_BENCHMARK_ENDPOINT_CONFIGS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkEndpointConfigType) GetAllowedValues() []GpuBenchmarkEndpointConfigType {
	return allowedGpuBenchmarkEndpointConfigTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkEndpointConfigType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkEndpointConfigType(value)
	return nil
}

// NewGpuBenchmarkEndpointConfigTypeFromValue returns a pointer to a valid GpuBenchmarkEndpointConfigType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkEndpointConfigTypeFromValue(v string) (*GpuBenchmarkEndpointConfigType, error) {
	ev := GpuBenchmarkEndpointConfigType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkEndpointConfigType: valid values are %v", v, allowedGpuBenchmarkEndpointConfigTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkEndpointConfigType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkEndpointConfigTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkEndpointConfigType value.
func (v GpuBenchmarkEndpointConfigType) Ptr() *GpuBenchmarkEndpointConfigType {
	return &v
}
