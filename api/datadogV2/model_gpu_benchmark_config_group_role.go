// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConfigGroupRole Role of a group of workers of the deployment.
type GpuBenchmarkConfigGroupRole string

// List of GpuBenchmarkConfigGroupRole.
const (
	GPUBENCHMARKCONFIGGROUPROLE_AGGREGATED GpuBenchmarkConfigGroupRole = "aggregated"
	GPUBENCHMARKCONFIGGROUPROLE_PREFILL    GpuBenchmarkConfigGroupRole = "prefill"
	GPUBENCHMARKCONFIGGROUPROLE_DECODE     GpuBenchmarkConfigGroupRole = "decode"
	GPUBENCHMARKCONFIGGROUPROLE_FRONTEND   GpuBenchmarkConfigGroupRole = "frontend"
)

var allowedGpuBenchmarkConfigGroupRoleEnumValues = []GpuBenchmarkConfigGroupRole{
	GPUBENCHMARKCONFIGGROUPROLE_AGGREGATED,
	GPUBENCHMARKCONFIGGROUPROLE_PREFILL,
	GPUBENCHMARKCONFIGGROUPROLE_DECODE,
	GPUBENCHMARKCONFIGGROUPROLE_FRONTEND,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkConfigGroupRole) GetAllowedValues() []GpuBenchmarkConfigGroupRole {
	return allowedGpuBenchmarkConfigGroupRoleEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkConfigGroupRole) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkConfigGroupRole(value)
	return nil
}

// NewGpuBenchmarkConfigGroupRoleFromValue returns a pointer to a valid GpuBenchmarkConfigGroupRole
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkConfigGroupRoleFromValue(v string) (*GpuBenchmarkConfigGroupRole, error) {
	ev := GpuBenchmarkConfigGroupRole(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkConfigGroupRole: valid values are %v", v, allowedGpuBenchmarkConfigGroupRoleEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkConfigGroupRole) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkConfigGroupRoleEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkConfigGroupRole value.
func (v GpuBenchmarkConfigGroupRole) Ptr() *GpuBenchmarkConfigGroupRole {
	return &v
}
