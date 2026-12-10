// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkLocationType Where runs execute: `datadog` sends traffic from Datadog's infrastructure to a public endpoint; `cluster` runs a Kubernetes Job in your cluster, through the Private Action Runner of its Cluster Agent.
type GpuBenchmarkLocationType string

// List of GpuBenchmarkLocationType.
const (
	GPUBENCHMARKLOCATIONTYPE_DATADOG GpuBenchmarkLocationType = "datadog"
	GPUBENCHMARKLOCATIONTYPE_CLUSTER GpuBenchmarkLocationType = "cluster"
)

var allowedGpuBenchmarkLocationTypeEnumValues = []GpuBenchmarkLocationType{
	GPUBENCHMARKLOCATIONTYPE_DATADOG,
	GPUBENCHMARKLOCATIONTYPE_CLUSTER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkLocationType) GetAllowedValues() []GpuBenchmarkLocationType {
	return allowedGpuBenchmarkLocationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkLocationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkLocationType(value)
	return nil
}

// NewGpuBenchmarkLocationTypeFromValue returns a pointer to a valid GpuBenchmarkLocationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkLocationTypeFromValue(v string) (*GpuBenchmarkLocationType, error) {
	ev := GpuBenchmarkLocationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkLocationType: valid values are %v", v, allowedGpuBenchmarkLocationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkLocationType) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkLocationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkLocationType value.
func (v GpuBenchmarkLocationType) Ptr() *GpuBenchmarkLocationType {
	return &v
}
