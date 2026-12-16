// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineXsiamDestinationType The destination type. The value should always be `xsiam`.
type ObservabilityPipelineXsiamDestinationType string

// List of ObservabilityPipelineXsiamDestinationType.
const (
	OBSERVABILITYPIPELINEXSIAMDESTINATIONTYPE_XSIAM ObservabilityPipelineXsiamDestinationType = "xsiam"
)

var allowedObservabilityPipelineXsiamDestinationTypeEnumValues = []ObservabilityPipelineXsiamDestinationType{
	OBSERVABILITYPIPELINEXSIAMDESTINATIONTYPE_XSIAM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineXsiamDestinationType) GetAllowedValues() []ObservabilityPipelineXsiamDestinationType {
	return allowedObservabilityPipelineXsiamDestinationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineXsiamDestinationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineXsiamDestinationType(value)
	return nil
}

// NewObservabilityPipelineXsiamDestinationTypeFromValue returns a pointer to a valid ObservabilityPipelineXsiamDestinationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineXsiamDestinationTypeFromValue(v string) (*ObservabilityPipelineXsiamDestinationType, error) {
	ev := ObservabilityPipelineXsiamDestinationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineXsiamDestinationType: valid values are %v", v, allowedObservabilityPipelineXsiamDestinationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineXsiamDestinationType) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineXsiamDestinationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineXsiamDestinationType value.
func (v ObservabilityPipelineXsiamDestinationType) Ptr() *ObservabilityPipelineXsiamDestinationType {
	return &v
}
