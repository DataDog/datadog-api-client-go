// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkEndpointConfigSource Where the declared configuration came from: written by hand (`declared`), or read from the Baseten API (`baseten_api`).
type GpuBenchmarkEndpointConfigSource string

// List of GpuBenchmarkEndpointConfigSource.
const (
	GPUBENCHMARKENDPOINTCONFIGSOURCE_DECLARED    GpuBenchmarkEndpointConfigSource = "declared"
	GPUBENCHMARKENDPOINTCONFIGSOURCE_BASETEN_API GpuBenchmarkEndpointConfigSource = "baseten_api"
)

var allowedGpuBenchmarkEndpointConfigSourceEnumValues = []GpuBenchmarkEndpointConfigSource{
	GPUBENCHMARKENDPOINTCONFIGSOURCE_DECLARED,
	GPUBENCHMARKENDPOINTCONFIGSOURCE_BASETEN_API,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkEndpointConfigSource) GetAllowedValues() []GpuBenchmarkEndpointConfigSource {
	return allowedGpuBenchmarkEndpointConfigSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkEndpointConfigSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkEndpointConfigSource(value)
	return nil
}

// NewGpuBenchmarkEndpointConfigSourceFromValue returns a pointer to a valid GpuBenchmarkEndpointConfigSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkEndpointConfigSourceFromValue(v string) (*GpuBenchmarkEndpointConfigSource, error) {
	ev := GpuBenchmarkEndpointConfigSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkEndpointConfigSource: valid values are %v", v, allowedGpuBenchmarkEndpointConfigSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkEndpointConfigSource) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkEndpointConfigSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkEndpointConfigSource value.
func (v GpuBenchmarkEndpointConfigSource) Ptr() *GpuBenchmarkEndpointConfigSource {
	return &v
}
