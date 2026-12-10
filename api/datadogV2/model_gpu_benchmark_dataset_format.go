// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetFormat The format of the records of a benchmark dataset.
type GpuBenchmarkDatasetFormat string

// List of GpuBenchmarkDatasetFormat.
const (
	GPUBENCHMARKDATASETFORMAT_MOONCAKE_TRACE GpuBenchmarkDatasetFormat = "mooncake_trace"
	GPUBENCHMARKDATASETFORMAT_WEKA_TRACE     GpuBenchmarkDatasetFormat = "weka_trace"
)

var allowedGpuBenchmarkDatasetFormatEnumValues = []GpuBenchmarkDatasetFormat{
	GPUBENCHMARKDATASETFORMAT_MOONCAKE_TRACE,
	GPUBENCHMARKDATASETFORMAT_WEKA_TRACE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDatasetFormat) GetAllowedValues() []GpuBenchmarkDatasetFormat {
	return allowedGpuBenchmarkDatasetFormatEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDatasetFormat) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDatasetFormat(value)
	return nil
}

// NewGpuBenchmarkDatasetFormatFromValue returns a pointer to a valid GpuBenchmarkDatasetFormat
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDatasetFormatFromValue(v string) (*GpuBenchmarkDatasetFormat, error) {
	ev := GpuBenchmarkDatasetFormat(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDatasetFormat: valid values are %v", v, allowedGpuBenchmarkDatasetFormatEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDatasetFormat) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDatasetFormatEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDatasetFormat value.
func (v GpuBenchmarkDatasetFormat) Ptr() *GpuBenchmarkDatasetFormat {
	return &v
}
