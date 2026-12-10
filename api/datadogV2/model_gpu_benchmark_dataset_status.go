// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetStatus The status of a benchmark dataset, `uploading` until its upload completes, then `ready`. A dataset in a cluster has nothing to upload, and is `ready` once created.
type GpuBenchmarkDatasetStatus string

// List of GpuBenchmarkDatasetStatus.
const (
	GPUBENCHMARKDATASETSTATUS_UPLOADING GpuBenchmarkDatasetStatus = "uploading"
	GPUBENCHMARKDATASETSTATUS_READY     GpuBenchmarkDatasetStatus = "ready"
)

var allowedGpuBenchmarkDatasetStatusEnumValues = []GpuBenchmarkDatasetStatus{
	GPUBENCHMARKDATASETSTATUS_UPLOADING,
	GPUBENCHMARKDATASETSTATUS_READY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDatasetStatus) GetAllowedValues() []GpuBenchmarkDatasetStatus {
	return allowedGpuBenchmarkDatasetStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDatasetStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDatasetStatus(value)
	return nil
}

// NewGpuBenchmarkDatasetStatusFromValue returns a pointer to a valid GpuBenchmarkDatasetStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDatasetStatusFromValue(v string) (*GpuBenchmarkDatasetStatus, error) {
	ev := GpuBenchmarkDatasetStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDatasetStatus: valid values are %v", v, allowedGpuBenchmarkDatasetStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDatasetStatus) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDatasetStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDatasetStatus value.
func (v GpuBenchmarkDatasetStatus) Ptr() *GpuBenchmarkDatasetStatus {
	return &v
}
