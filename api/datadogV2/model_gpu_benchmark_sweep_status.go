// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepStatus Status of a sweep.
type GpuBenchmarkSweepStatus string

// List of GpuBenchmarkSweepStatus.
const (
	GPUBENCHMARKSWEEPSTATUS_QUEUED    GpuBenchmarkSweepStatus = "queued"
	GPUBENCHMARKSWEEPSTATUS_RUNNING   GpuBenchmarkSweepStatus = "running"
	GPUBENCHMARKSWEEPSTATUS_COMPLETED GpuBenchmarkSweepStatus = "completed"
	GPUBENCHMARKSWEEPSTATUS_CANCELLED GpuBenchmarkSweepStatus = "cancelled"
	GPUBENCHMARKSWEEPSTATUS_FAILED    GpuBenchmarkSweepStatus = "failed"
)

var allowedGpuBenchmarkSweepStatusEnumValues = []GpuBenchmarkSweepStatus{
	GPUBENCHMARKSWEEPSTATUS_QUEUED,
	GPUBENCHMARKSWEEPSTATUS_RUNNING,
	GPUBENCHMARKSWEEPSTATUS_COMPLETED,
	GPUBENCHMARKSWEEPSTATUS_CANCELLED,
	GPUBENCHMARKSWEEPSTATUS_FAILED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkSweepStatus) GetAllowedValues() []GpuBenchmarkSweepStatus {
	return allowedGpuBenchmarkSweepStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkSweepStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkSweepStatus(value)
	return nil
}

// NewGpuBenchmarkSweepStatusFromValue returns a pointer to a valid GpuBenchmarkSweepStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkSweepStatusFromValue(v string) (*GpuBenchmarkSweepStatus, error) {
	ev := GpuBenchmarkSweepStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkSweepStatus: valid values are %v", v, allowedGpuBenchmarkSweepStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkSweepStatus) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkSweepStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkSweepStatus value.
func (v GpuBenchmarkSweepStatus) Ptr() *GpuBenchmarkSweepStatus {
	return &v
}
