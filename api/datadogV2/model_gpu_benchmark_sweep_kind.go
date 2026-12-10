// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepKind Kind of sweep. `search` finds the highest concurrency whose share of requests within the targets reaches `goodput_threshold`, and needs targets; `curve` runs every concurrency in `concurrency_levels`.
type GpuBenchmarkSweepKind string

// List of GpuBenchmarkSweepKind.
const (
	GPUBENCHMARKSWEEPKIND_SEARCH GpuBenchmarkSweepKind = "search"
	GPUBENCHMARKSWEEPKIND_CURVE  GpuBenchmarkSweepKind = "curve"
)

var allowedGpuBenchmarkSweepKindEnumValues = []GpuBenchmarkSweepKind{
	GPUBENCHMARKSWEEPKIND_SEARCH,
	GPUBENCHMARKSWEEPKIND_CURVE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkSweepKind) GetAllowedValues() []GpuBenchmarkSweepKind {
	return allowedGpuBenchmarkSweepKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkSweepKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkSweepKind(value)
	return nil
}

// NewGpuBenchmarkSweepKindFromValue returns a pointer to a valid GpuBenchmarkSweepKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkSweepKindFromValue(v string) (*GpuBenchmarkSweepKind, error) {
	ev := GpuBenchmarkSweepKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkSweepKind: valid values are %v", v, allowedGpuBenchmarkSweepKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkSweepKind) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkSweepKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkSweepKind value.
func (v GpuBenchmarkSweepKind) Ptr() *GpuBenchmarkSweepKind {
	return &v
}
