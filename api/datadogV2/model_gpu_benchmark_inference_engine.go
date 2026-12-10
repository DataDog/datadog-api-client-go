// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkInferenceEngine Inference engine of the deployment.
type GpuBenchmarkInferenceEngine string

// List of GpuBenchmarkInferenceEngine.
const (
	GPUBENCHMARKINFERENCEENGINE_VLLM    GpuBenchmarkInferenceEngine = "vllm"
	GPUBENCHMARKINFERENCEENGINE_SGLANG  GpuBenchmarkInferenceEngine = "sglang"
	GPUBENCHMARKINFERENCEENGINE_TRTLLM  GpuBenchmarkInferenceEngine = "trtllm"
	GPUBENCHMARKINFERENCEENGINE_UNKNOWN GpuBenchmarkInferenceEngine = "unknown"
)

var allowedGpuBenchmarkInferenceEngineEnumValues = []GpuBenchmarkInferenceEngine{
	GPUBENCHMARKINFERENCEENGINE_VLLM,
	GPUBENCHMARKINFERENCEENGINE_SGLANG,
	GPUBENCHMARKINFERENCEENGINE_TRTLLM,
	GPUBENCHMARKINFERENCEENGINE_UNKNOWN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkInferenceEngine) GetAllowedValues() []GpuBenchmarkInferenceEngine {
	return allowedGpuBenchmarkInferenceEngineEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkInferenceEngine) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkInferenceEngine(value)
	return nil
}

// NewGpuBenchmarkInferenceEngineFromValue returns a pointer to a valid GpuBenchmarkInferenceEngine
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkInferenceEngineFromValue(v string) (*GpuBenchmarkInferenceEngine, error) {
	ev := GpuBenchmarkInferenceEngine(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkInferenceEngine: valid values are %v", v, allowedGpuBenchmarkInferenceEngineEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkInferenceEngine) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkInferenceEngineEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkInferenceEngine value.
func (v GpuBenchmarkInferenceEngine) Ptr() *GpuBenchmarkInferenceEngine {
	return &v
}
