// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetPartEncoding The encoding of an uploaded part, `gzip` when the part was sent gzipped, `identity` otherwise.
type GpuBenchmarkDatasetPartEncoding string

// List of GpuBenchmarkDatasetPartEncoding.
const (
	GPUBENCHMARKDATASETPARTENCODING_GZIP     GpuBenchmarkDatasetPartEncoding = "gzip"
	GPUBENCHMARKDATASETPARTENCODING_IDENTITY GpuBenchmarkDatasetPartEncoding = "identity"
)

var allowedGpuBenchmarkDatasetPartEncodingEnumValues = []GpuBenchmarkDatasetPartEncoding{
	GPUBENCHMARKDATASETPARTENCODING_GZIP,
	GPUBENCHMARKDATASETPARTENCODING_IDENTITY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDatasetPartEncoding) GetAllowedValues() []GpuBenchmarkDatasetPartEncoding {
	return allowedGpuBenchmarkDatasetPartEncodingEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDatasetPartEncoding) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDatasetPartEncoding(value)
	return nil
}

// NewGpuBenchmarkDatasetPartEncodingFromValue returns a pointer to a valid GpuBenchmarkDatasetPartEncoding
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDatasetPartEncodingFromValue(v string) (*GpuBenchmarkDatasetPartEncoding, error) {
	ev := GpuBenchmarkDatasetPartEncoding(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDatasetPartEncoding: valid values are %v", v, allowedGpuBenchmarkDatasetPartEncodingEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDatasetPartEncoding) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDatasetPartEncodingEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDatasetPartEncoding value.
func (v GpuBenchmarkDatasetPartEncoding) Ptr() *GpuBenchmarkDatasetPartEncoding {
	return &v
}
