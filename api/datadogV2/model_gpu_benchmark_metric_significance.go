// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkMetricSignificance Whether a delta is beyond noise: the Welch t-test (p < 0.05) for means, a 2% band otherwise.
type GpuBenchmarkMetricSignificance string

// List of GpuBenchmarkMetricSignificance.
const (
	GPUBENCHMARKMETRICSIGNIFICANCE_SIGNIFICANT  GpuBenchmarkMetricSignificance = "significant"
	GPUBENCHMARKMETRICSIGNIFICANCE_WITHIN_NOISE GpuBenchmarkMetricSignificance = "within_noise"
)

var allowedGpuBenchmarkMetricSignificanceEnumValues = []GpuBenchmarkMetricSignificance{
	GPUBENCHMARKMETRICSIGNIFICANCE_SIGNIFICANT,
	GPUBENCHMARKMETRICSIGNIFICANCE_WITHIN_NOISE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkMetricSignificance) GetAllowedValues() []GpuBenchmarkMetricSignificance {
	return allowedGpuBenchmarkMetricSignificanceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkMetricSignificance) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkMetricSignificance(value)
	return nil
}

// NewGpuBenchmarkMetricSignificanceFromValue returns a pointer to a valid GpuBenchmarkMetricSignificance
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkMetricSignificanceFromValue(v string) (*GpuBenchmarkMetricSignificance, error) {
	ev := GpuBenchmarkMetricSignificance(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkMetricSignificance: valid values are %v", v, allowedGpuBenchmarkMetricSignificanceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkMetricSignificance) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkMetricSignificanceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkMetricSignificance value.
func (v GpuBenchmarkMetricSignificance) Ptr() *GpuBenchmarkMetricSignificance {
	return &v
}
