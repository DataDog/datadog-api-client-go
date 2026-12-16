// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineXsiamDestinationEncoding Encoding format for log events.
type ObservabilityPipelineXsiamDestinationEncoding string

// List of ObservabilityPipelineXsiamDestinationEncoding.
const (
	OBSERVABILITYPIPELINEXSIAMDESTINATIONENCODING_JSON        ObservabilityPipelineXsiamDestinationEncoding = "json"
	OBSERVABILITYPIPELINEXSIAMDESTINATIONENCODING_RAW_MESSAGE ObservabilityPipelineXsiamDestinationEncoding = "raw_message"
)

var allowedObservabilityPipelineXsiamDestinationEncodingEnumValues = []ObservabilityPipelineXsiamDestinationEncoding{
	OBSERVABILITYPIPELINEXSIAMDESTINATIONENCODING_JSON,
	OBSERVABILITYPIPELINEXSIAMDESTINATIONENCODING_RAW_MESSAGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineXsiamDestinationEncoding) GetAllowedValues() []ObservabilityPipelineXsiamDestinationEncoding {
	return allowedObservabilityPipelineXsiamDestinationEncodingEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineXsiamDestinationEncoding) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineXsiamDestinationEncoding(value)
	return nil
}

// NewObservabilityPipelineXsiamDestinationEncodingFromValue returns a pointer to a valid ObservabilityPipelineXsiamDestinationEncoding
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineXsiamDestinationEncodingFromValue(v string) (*ObservabilityPipelineXsiamDestinationEncoding, error) {
	ev := ObservabilityPipelineXsiamDestinationEncoding(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineXsiamDestinationEncoding: valid values are %v", v, allowedObservabilityPipelineXsiamDestinationEncodingEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineXsiamDestinationEncoding) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineXsiamDestinationEncodingEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineXsiamDestinationEncoding value.
func (v ObservabilityPipelineXsiamDestinationEncoding) Ptr() *ObservabilityPipelineXsiamDestinationEncoding {
	return &v
}
