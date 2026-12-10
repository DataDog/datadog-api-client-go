// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetPartType The JSON:API type of an uploaded benchmark dataset part.
type GpuBenchmarkDatasetPartType string

// List of GpuBenchmarkDatasetPartType.
const (
	GPUBENCHMARKDATASETPARTTYPE_GPU_BENCHMARK_DATASET_PARTS GpuBenchmarkDatasetPartType = "gpu_benchmark_dataset_parts"
)

var allowedGpuBenchmarkDatasetPartTypeEnumValues = []GpuBenchmarkDatasetPartType{
	GPUBENCHMARKDATASETPARTTYPE_GPU_BENCHMARK_DATASET_PARTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDatasetPartType) GetAllowedValues() []GpuBenchmarkDatasetPartType {
	return allowedGpuBenchmarkDatasetPartTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDatasetPartType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDatasetPartType(value)
	return nil
}

// NewGpuBenchmarkDatasetPartTypeFromValue returns a pointer to a valid GpuBenchmarkDatasetPartType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDatasetPartTypeFromValue(v string) (*GpuBenchmarkDatasetPartType, error) {
	ev := GpuBenchmarkDatasetPartType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDatasetPartType: valid values are %v", v, allowedGpuBenchmarkDatasetPartTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDatasetPartType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDatasetPartTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDatasetPartType value.
func (v GpuBenchmarkDatasetPartType) Ptr() *GpuBenchmarkDatasetPartType {
	return &v
}
