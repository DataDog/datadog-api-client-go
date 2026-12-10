// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDeploymentSource The metrics a model deployment is read from.
type GpuBenchmarkDeploymentSource string

// List of GpuBenchmarkDeploymentSource.
const (
	GPUBENCHMARKDEPLOYMENTSOURCE_DYNAMO GpuBenchmarkDeploymentSource = "dynamo"
	GPUBENCHMARKDEPLOYMENTSOURCE_VLLM   GpuBenchmarkDeploymentSource = "vllm"
	GPUBENCHMARKDEPLOYMENTSOURCE_SGLANG GpuBenchmarkDeploymentSource = "sglang"
)

var allowedGpuBenchmarkDeploymentSourceEnumValues = []GpuBenchmarkDeploymentSource{
	GPUBENCHMARKDEPLOYMENTSOURCE_DYNAMO,
	GPUBENCHMARKDEPLOYMENTSOURCE_VLLM,
	GPUBENCHMARKDEPLOYMENTSOURCE_SGLANG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDeploymentSource) GetAllowedValues() []GpuBenchmarkDeploymentSource {
	return allowedGpuBenchmarkDeploymentSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDeploymentSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDeploymentSource(value)
	return nil
}

// NewGpuBenchmarkDeploymentSourceFromValue returns a pointer to a valid GpuBenchmarkDeploymentSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDeploymentSourceFromValue(v string) (*GpuBenchmarkDeploymentSource, error) {
	ev := GpuBenchmarkDeploymentSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDeploymentSource: valid values are %v", v, allowedGpuBenchmarkDeploymentSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDeploymentSource) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDeploymentSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDeploymentSource value.
func (v GpuBenchmarkDeploymentSource) Ptr() *GpuBenchmarkDeploymentSource {
	return &v
}
