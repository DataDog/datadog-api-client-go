// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDeploymentTagKey The tag that names a model deployment.
type GpuBenchmarkDeploymentTagKey string

// List of GpuBenchmarkDeploymentTagKey.
const (
	GPUBENCHMARKDEPLOYMENTTAGKEY_DYNAMO_GRAPH_DEPLOYMENT GpuBenchmarkDeploymentTagKey = "dynamo_graph_deployment"
	GPUBENCHMARKDEPLOYMENTTAGKEY_APP                     GpuBenchmarkDeploymentTagKey = "app"
	GPUBENCHMARKDEPLOYMENTTAGKEY_SERVICE                 GpuBenchmarkDeploymentTagKey = "service"
)

var allowedGpuBenchmarkDeploymentTagKeyEnumValues = []GpuBenchmarkDeploymentTagKey{
	GPUBENCHMARKDEPLOYMENTTAGKEY_DYNAMO_GRAPH_DEPLOYMENT,
	GPUBENCHMARKDEPLOYMENTTAGKEY_APP,
	GPUBENCHMARKDEPLOYMENTTAGKEY_SERVICE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDeploymentTagKey) GetAllowedValues() []GpuBenchmarkDeploymentTagKey {
	return allowedGpuBenchmarkDeploymentTagKeyEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDeploymentTagKey) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDeploymentTagKey(value)
	return nil
}

// NewGpuBenchmarkDeploymentTagKeyFromValue returns a pointer to a valid GpuBenchmarkDeploymentTagKey
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDeploymentTagKeyFromValue(v string) (*GpuBenchmarkDeploymentTagKey, error) {
	ev := GpuBenchmarkDeploymentTagKey(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDeploymentTagKey: valid values are %v", v, allowedGpuBenchmarkDeploymentTagKeyEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDeploymentTagKey) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDeploymentTagKeyEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDeploymentTagKey value.
func (v GpuBenchmarkDeploymentTagKey) Ptr() *GpuBenchmarkDeploymentTagKey {
	return &v
}
