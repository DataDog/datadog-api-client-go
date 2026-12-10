// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetReplay How a dataset is replayed: `concurrency` has `concurrency` users replay its sessions, honoring their recorded delays; `timestamps` sends each request at its recorded time, with `concurrency` as a cap and no warm-up, and needs a dataset whose records all have a timestamp.
type GpuBenchmarkDatasetReplay string

// List of GpuBenchmarkDatasetReplay.
const (
	GPUBENCHMARKDATASETREPLAY_CONCURRENCY GpuBenchmarkDatasetReplay = "concurrency"
	GPUBENCHMARKDATASETREPLAY_TIMESTAMPS  GpuBenchmarkDatasetReplay = "timestamps"
)

var allowedGpuBenchmarkDatasetReplayEnumValues = []GpuBenchmarkDatasetReplay{
	GPUBENCHMARKDATASETREPLAY_CONCURRENCY,
	GPUBENCHMARKDATASETREPLAY_TIMESTAMPS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkDatasetReplay) GetAllowedValues() []GpuBenchmarkDatasetReplay {
	return allowedGpuBenchmarkDatasetReplayEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkDatasetReplay) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkDatasetReplay(value)
	return nil
}

// NewGpuBenchmarkDatasetReplayFromValue returns a pointer to a valid GpuBenchmarkDatasetReplay
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkDatasetReplayFromValue(v string) (*GpuBenchmarkDatasetReplay, error) {
	ev := GpuBenchmarkDatasetReplay(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkDatasetReplay: valid values are %v", v, allowedGpuBenchmarkDatasetReplayEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkDatasetReplay) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkDatasetReplayEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkDatasetReplay value.
func (v GpuBenchmarkDatasetReplay) Ptr() *GpuBenchmarkDatasetReplay {
	return &v
}
