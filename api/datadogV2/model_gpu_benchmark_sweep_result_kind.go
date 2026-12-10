// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepResultKind Outcome of a sweep: `found` (a level above the result failed), `reached_max` (the highest level tried passed, so the result is a lower bound) or `none` (even the lowest level failed).
type GpuBenchmarkSweepResultKind string

// List of GpuBenchmarkSweepResultKind.
const (
	GPUBENCHMARKSWEEPRESULTKIND_FOUND       GpuBenchmarkSweepResultKind = "found"
	GPUBENCHMARKSWEEPRESULTKIND_REACHED_MAX GpuBenchmarkSweepResultKind = "reached_max"
	GPUBENCHMARKSWEEPRESULTKIND_NONE        GpuBenchmarkSweepResultKind = "none"
)

var allowedGpuBenchmarkSweepResultKindEnumValues = []GpuBenchmarkSweepResultKind{
	GPUBENCHMARKSWEEPRESULTKIND_FOUND,
	GPUBENCHMARKSWEEPRESULTKIND_REACHED_MAX,
	GPUBENCHMARKSWEEPRESULTKIND_NONE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkSweepResultKind) GetAllowedValues() []GpuBenchmarkSweepResultKind {
	return allowedGpuBenchmarkSweepResultKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkSweepResultKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkSweepResultKind(value)
	return nil
}

// NewGpuBenchmarkSweepResultKindFromValue returns a pointer to a valid GpuBenchmarkSweepResultKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkSweepResultKindFromValue(v string) (*GpuBenchmarkSweepResultKind, error) {
	ev := GpuBenchmarkSweepResultKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkSweepResultKind: valid values are %v", v, allowedGpuBenchmarkSweepResultKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkSweepResultKind) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkSweepResultKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkSweepResultKind value.
func (v GpuBenchmarkSweepResultKind) Ptr() *GpuBenchmarkSweepResultKind {
	return &v
}
