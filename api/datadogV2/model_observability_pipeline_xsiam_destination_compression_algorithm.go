// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineXsiamDestinationCompressionAlgorithm The compression algorithm used for the Xsiam destination.
type ObservabilityPipelineXsiamDestinationCompressionAlgorithm string

// List of ObservabilityPipelineXsiamDestinationCompressionAlgorithm.
const (
	OBSERVABILITYPIPELINEXSIAMDESTINATIONCOMPRESSIONALGORITHM_GZIP ObservabilityPipelineXsiamDestinationCompressionAlgorithm = "gzip"
	OBSERVABILITYPIPELINEXSIAMDESTINATIONCOMPRESSIONALGORITHM_ZLIB ObservabilityPipelineXsiamDestinationCompressionAlgorithm = "zlib"
)

var allowedObservabilityPipelineXsiamDestinationCompressionAlgorithmEnumValues = []ObservabilityPipelineXsiamDestinationCompressionAlgorithm{
	OBSERVABILITYPIPELINEXSIAMDESTINATIONCOMPRESSIONALGORITHM_GZIP,
	OBSERVABILITYPIPELINEXSIAMDESTINATIONCOMPRESSIONALGORITHM_ZLIB,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineXsiamDestinationCompressionAlgorithm) GetAllowedValues() []ObservabilityPipelineXsiamDestinationCompressionAlgorithm {
	return allowedObservabilityPipelineXsiamDestinationCompressionAlgorithmEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineXsiamDestinationCompressionAlgorithm) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineXsiamDestinationCompressionAlgorithm(value)
	return nil
}

// NewObservabilityPipelineXsiamDestinationCompressionAlgorithmFromValue returns a pointer to a valid ObservabilityPipelineXsiamDestinationCompressionAlgorithm
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineXsiamDestinationCompressionAlgorithmFromValue(v string) (*ObservabilityPipelineXsiamDestinationCompressionAlgorithm, error) {
	ev := ObservabilityPipelineXsiamDestinationCompressionAlgorithm(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineXsiamDestinationCompressionAlgorithm: valid values are %v", v, allowedObservabilityPipelineXsiamDestinationCompressionAlgorithmEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineXsiamDestinationCompressionAlgorithm) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineXsiamDestinationCompressionAlgorithmEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineXsiamDestinationCompressionAlgorithm value.
func (v ObservabilityPipelineXsiamDestinationCompressionAlgorithm) Ptr() *ObservabilityPipelineXsiamDestinationCompressionAlgorithm {
	return &v
}
