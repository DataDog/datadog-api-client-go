// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceType The source type. Always `database`.
type ObservabilityPipelineDatabaseSourceType string

// List of ObservabilityPipelineDatabaseSourceType.
const (
	OBSERVABILITYPIPELINEDATABASESOURCETYPE_DATABASE ObservabilityPipelineDatabaseSourceType = "database"
)

var allowedObservabilityPipelineDatabaseSourceTypeEnumValues = []ObservabilityPipelineDatabaseSourceType{
	OBSERVABILITYPIPELINEDATABASESOURCETYPE_DATABASE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ObservabilityPipelineDatabaseSourceType) GetAllowedValues() []ObservabilityPipelineDatabaseSourceType {
	return allowedObservabilityPipelineDatabaseSourceTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ObservabilityPipelineDatabaseSourceType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ObservabilityPipelineDatabaseSourceType(value)
	return nil
}

// NewObservabilityPipelineDatabaseSourceTypeFromValue returns a pointer to a valid ObservabilityPipelineDatabaseSourceType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewObservabilityPipelineDatabaseSourceTypeFromValue(v string) (*ObservabilityPipelineDatabaseSourceType, error) {
	ev := ObservabilityPipelineDatabaseSourceType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ObservabilityPipelineDatabaseSourceType: valid values are %v", v, allowedObservabilityPipelineDatabaseSourceTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ObservabilityPipelineDatabaseSourceType) IsValid() bool {
	for _, existing := range allowedObservabilityPipelineDatabaseSourceTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ObservabilityPipelineDatabaseSourceType value.
func (v ObservabilityPipelineDatabaseSourceType) Ptr() *ObservabilityPipelineDatabaseSourceType {
	return &v
}
