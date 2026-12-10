// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConfigSettingSource Where a setting was read: the deployment's manifest, its metrics, or its endpoint; or, for a configuration the client declared, `declared` or `baseten_api` (read from the Baseten API).
type GpuBenchmarkConfigSettingSource string

// List of GpuBenchmarkConfigSettingSource.
const (
	GPUBENCHMARKCONFIGSETTINGSOURCE_MANIFEST    GpuBenchmarkConfigSettingSource = "manifest"
	GPUBENCHMARKCONFIGSETTINGSOURCE_METRICS     GpuBenchmarkConfigSettingSource = "metrics"
	GPUBENCHMARKCONFIGSETTINGSOURCE_ENDPOINT    GpuBenchmarkConfigSettingSource = "endpoint"
	GPUBENCHMARKCONFIGSETTINGSOURCE_DECLARED    GpuBenchmarkConfigSettingSource = "declared"
	GPUBENCHMARKCONFIGSETTINGSOURCE_BASETEN_API GpuBenchmarkConfigSettingSource = "baseten_api"
)

var allowedGpuBenchmarkConfigSettingSourceEnumValues = []GpuBenchmarkConfigSettingSource{
	GPUBENCHMARKCONFIGSETTINGSOURCE_MANIFEST,
	GPUBENCHMARKCONFIGSETTINGSOURCE_METRICS,
	GPUBENCHMARKCONFIGSETTINGSOURCE_ENDPOINT,
	GPUBENCHMARKCONFIGSETTINGSOURCE_DECLARED,
	GPUBENCHMARKCONFIGSETTINGSOURCE_BASETEN_API,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkConfigSettingSource) GetAllowedValues() []GpuBenchmarkConfigSettingSource {
	return allowedGpuBenchmarkConfigSettingSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkConfigSettingSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkConfigSettingSource(value)
	return nil
}

// NewGpuBenchmarkConfigSettingSourceFromValue returns a pointer to a valid GpuBenchmarkConfigSettingSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkConfigSettingSourceFromValue(v string) (*GpuBenchmarkConfigSettingSource, error) {
	ev := GpuBenchmarkConfigSettingSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkConfigSettingSource: valid values are %v", v, allowedGpuBenchmarkConfigSettingSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkConfigSettingSource) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkConfigSettingSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkConfigSettingSource value.
func (v GpuBenchmarkConfigSettingSource) Ptr() *GpuBenchmarkConfigSettingSource {
	return &v
}
