// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunStatus Status of a run. `queued`, `applying`, `running` and `collecting` are in progress; `completed`, `cancelled`, `failed`, `invalid` and `timeout` are final.
type GpuBenchmarkRunStatus string

// List of GpuBenchmarkRunStatus.
const (
	GPUBENCHMARKRUNSTATUS_QUEUED     GpuBenchmarkRunStatus = "queued"
	GPUBENCHMARKRUNSTATUS_APPLYING   GpuBenchmarkRunStatus = "applying"
	GPUBENCHMARKRUNSTATUS_RUNNING    GpuBenchmarkRunStatus = "running"
	GPUBENCHMARKRUNSTATUS_COLLECTING GpuBenchmarkRunStatus = "collecting"
	GPUBENCHMARKRUNSTATUS_COMPLETED  GpuBenchmarkRunStatus = "completed"
	GPUBENCHMARKRUNSTATUS_CANCELLED  GpuBenchmarkRunStatus = "cancelled"
	GPUBENCHMARKRUNSTATUS_FAILED     GpuBenchmarkRunStatus = "failed"
	GPUBENCHMARKRUNSTATUS_INVALID    GpuBenchmarkRunStatus = "invalid"
	GPUBENCHMARKRUNSTATUS_TIMEOUT    GpuBenchmarkRunStatus = "timeout"
)

var allowedGpuBenchmarkRunStatusEnumValues = []GpuBenchmarkRunStatus{
	GPUBENCHMARKRUNSTATUS_QUEUED,
	GPUBENCHMARKRUNSTATUS_APPLYING,
	GPUBENCHMARKRUNSTATUS_RUNNING,
	GPUBENCHMARKRUNSTATUS_COLLECTING,
	GPUBENCHMARKRUNSTATUS_COMPLETED,
	GPUBENCHMARKRUNSTATUS_CANCELLED,
	GPUBENCHMARKRUNSTATUS_FAILED,
	GPUBENCHMARKRUNSTATUS_INVALID,
	GPUBENCHMARKRUNSTATUS_TIMEOUT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkRunStatus) GetAllowedValues() []GpuBenchmarkRunStatus {
	return allowedGpuBenchmarkRunStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkRunStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkRunStatus(value)
	return nil
}

// NewGpuBenchmarkRunStatusFromValue returns a pointer to a valid GpuBenchmarkRunStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkRunStatusFromValue(v string) (*GpuBenchmarkRunStatus, error) {
	ev := GpuBenchmarkRunStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkRunStatus: valid values are %v", v, allowedGpuBenchmarkRunStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkRunStatus) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkRunStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkRunStatus value.
func (v GpuBenchmarkRunStatus) Ptr() *GpuBenchmarkRunStatus {
	return &v
}
