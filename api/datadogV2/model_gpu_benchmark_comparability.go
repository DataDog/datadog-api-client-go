// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkComparability Whether two runs measure the same thing. `settings_changed`: a field of the run definition differs; across benchmarks, only the workload and the request body count. `source_changed`: the settings match, but only one of the runs was imported, so they were measured from different networks.
type GpuBenchmarkComparability string

// List of GpuBenchmarkComparability.
const (
	GPUBENCHMARKCOMPARABILITY_COMPARABLE       GpuBenchmarkComparability = "comparable"
	GPUBENCHMARKCOMPARABILITY_SETTINGS_CHANGED GpuBenchmarkComparability = "settings_changed"
	GPUBENCHMARKCOMPARABILITY_SOURCE_CHANGED   GpuBenchmarkComparability = "source_changed"
)

var allowedGpuBenchmarkComparabilityEnumValues = []GpuBenchmarkComparability{
	GPUBENCHMARKCOMPARABILITY_COMPARABLE,
	GPUBENCHMARKCOMPARABILITY_SETTINGS_CHANGED,
	GPUBENCHMARKCOMPARABILITY_SOURCE_CHANGED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkComparability) GetAllowedValues() []GpuBenchmarkComparability {
	return allowedGpuBenchmarkComparabilityEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkComparability) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkComparability(value)
	return nil
}

// NewGpuBenchmarkComparabilityFromValue returns a pointer to a valid GpuBenchmarkComparability
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkComparabilityFromValue(v string) (*GpuBenchmarkComparability, error) {
	ev := GpuBenchmarkComparability(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkComparability: valid values are %v", v, allowedGpuBenchmarkComparabilityEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkComparability) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkComparabilityEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkComparability value.
func (v GpuBenchmarkComparability) Ptr() *GpuBenchmarkComparability {
	return &v
}
