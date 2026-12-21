// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkCostSource Where the price comes from. `benchmark` is the benchmark's `gpu.hour_price_usd`;
// `cloud_cost_management` is Cloud Cost Management's on-demand catalog price of each GPU's
// instance; `list_price` is an on-demand cloud list price for the GPU model, used for at
// least one GPU.
type GpuBenchmarkCostSource string

// List of GpuBenchmarkCostSource.
const (
	GPUBENCHMARKCOSTSOURCE_BENCHMARK             GpuBenchmarkCostSource = "benchmark"
	GPUBENCHMARKCOSTSOURCE_CLOUD_COST_MANAGEMENT GpuBenchmarkCostSource = "cloud_cost_management"
	GPUBENCHMARKCOSTSOURCE_LIST_PRICE            GpuBenchmarkCostSource = "list_price"
)

var allowedGpuBenchmarkCostSourceEnumValues = []GpuBenchmarkCostSource{
	GPUBENCHMARKCOSTSOURCE_BENCHMARK,
	GPUBENCHMARKCOSTSOURCE_CLOUD_COST_MANAGEMENT,
	GPUBENCHMARKCOSTSOURCE_LIST_PRICE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkCostSource) GetAllowedValues() []GpuBenchmarkCostSource {
	return allowedGpuBenchmarkCostSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkCostSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkCostSource(value)
	return nil
}

// NewGpuBenchmarkCostSourceFromValue returns a pointer to a valid GpuBenchmarkCostSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkCostSourceFromValue(v string) (*GpuBenchmarkCostSource, error) {
	ev := GpuBenchmarkCostSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkCostSource: valid values are %v", v, allowedGpuBenchmarkCostSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkCostSource) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkCostSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkCostSource value.
func (v GpuBenchmarkCostSource) Ptr() *GpuBenchmarkCostSource {
	return &v
}
