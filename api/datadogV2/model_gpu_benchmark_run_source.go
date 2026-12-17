// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunSource Who ran the run: `datadog` from Datadog's infrastructure, `cluster` in your cluster through its Private Action Runner, or `imported`: run by you and imported from its AIPerf summary.
type GpuBenchmarkRunSource string

// List of GpuBenchmarkRunSource.
const (
	GPUBENCHMARKRUNSOURCE_DATADOG  GpuBenchmarkRunSource = "datadog"
	GPUBENCHMARKRUNSOURCE_CLUSTER  GpuBenchmarkRunSource = "cluster"
	GPUBENCHMARKRUNSOURCE_IMPORTED GpuBenchmarkRunSource = "imported"
)

var allowedGpuBenchmarkRunSourceEnumValues = []GpuBenchmarkRunSource{
	GPUBENCHMARKRUNSOURCE_DATADOG,
	GPUBENCHMARKRUNSOURCE_CLUSTER,
	GPUBENCHMARKRUNSOURCE_IMPORTED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkRunSource) GetAllowedValues() []GpuBenchmarkRunSource {
	return allowedGpuBenchmarkRunSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkRunSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkRunSource(value)
	return nil
}

// NewGpuBenchmarkRunSourceFromValue returns a pointer to a valid GpuBenchmarkRunSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkRunSourceFromValue(v string) (*GpuBenchmarkRunSource, error) {
	ev := GpuBenchmarkRunSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkRunSource: valid values are %v", v, allowedGpuBenchmarkRunSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkRunSource) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkRunSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkRunSource value.
func (v GpuBenchmarkRunSource) Ptr() *GpuBenchmarkRunSource {
	return &v
}
