// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConfigCaptureStatus Whether every source of the configuration was read: `complete`, `partial` (a source could not be read) or `failed` (none could).
type GpuBenchmarkConfigCaptureStatus string

// List of GpuBenchmarkConfigCaptureStatus.
const (
	GPUBENCHMARKCONFIGCAPTURESTATUS_COMPLETE GpuBenchmarkConfigCaptureStatus = "complete"
	GPUBENCHMARKCONFIGCAPTURESTATUS_PARTIAL  GpuBenchmarkConfigCaptureStatus = "partial"
	GPUBENCHMARKCONFIGCAPTURESTATUS_FAILED   GpuBenchmarkConfigCaptureStatus = "failed"
)

var allowedGpuBenchmarkConfigCaptureStatusEnumValues = []GpuBenchmarkConfigCaptureStatus{
	GPUBENCHMARKCONFIGCAPTURESTATUS_COMPLETE,
	GPUBENCHMARKCONFIGCAPTURESTATUS_PARTIAL,
	GPUBENCHMARKCONFIGCAPTURESTATUS_FAILED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkConfigCaptureStatus) GetAllowedValues() []GpuBenchmarkConfigCaptureStatus {
	return allowedGpuBenchmarkConfigCaptureStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkConfigCaptureStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkConfigCaptureStatus(value)
	return nil
}

// NewGpuBenchmarkConfigCaptureStatusFromValue returns a pointer to a valid GpuBenchmarkConfigCaptureStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkConfigCaptureStatusFromValue(v string) (*GpuBenchmarkConfigCaptureStatus, error) {
	ev := GpuBenchmarkConfigCaptureStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkConfigCaptureStatus: valid values are %v", v, allowedGpuBenchmarkConfigCaptureStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkConfigCaptureStatus) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkConfigCaptureStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkConfigCaptureStatus value.
func (v GpuBenchmarkConfigCaptureStatus) Ptr() *GpuBenchmarkConfigCaptureStatus {
	return &v
}
