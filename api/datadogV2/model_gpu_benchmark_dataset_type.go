// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetType The JSON:API type of a benchmark dataset.
type GpuBenchmarkDatasetType string

// List of GpuBenchmarkDatasetType.
const (
	GPUBENCHMARKDATASETTYPE_GPU_BENCHMARK_DATASETS GpuBenchmarkDatasetType = "gpu_benchmark_datasets"
)

var allowedGpuBenchmarkDatasetTypeEnumValues = []GpuBenchmarkDatasetType{
	GPUBENCHMARKDATASETTYPE_GPU_BENCHMARK_DATASETS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDatasetType) GetAllowedValues() []GpuBenchmarkDatasetType {
	return allowedGpuBenchmarkDatasetTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDatasetType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDatasetType(value)
	return nil
}

// NewGpuBenchmarkDatasetTypeFromValue returns a pointer to a valid GpuBenchmarkDatasetType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDatasetTypeFromValue(v string) (*GpuBenchmarkDatasetType, error) {
	ev := GpuBenchmarkDatasetType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDatasetType: valid values are %v", v, allowedGpuBenchmarkDatasetTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDatasetType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDatasetTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDatasetType value.
func (v GpuBenchmarkDatasetType) Ptr() *GpuBenchmarkDatasetType {
	return &v
}
