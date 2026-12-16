// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleLowercaseTransformationType Indicates that the transformation lowercases a Page text field.
type RoutingRuleLowercaseTransformationType string

// List of RoutingRuleLowercaseTransformationType.
const (
	ROUTINGRULELOWERCASETRANSFORMATIONTYPE_LOWERCASE RoutingRuleLowercaseTransformationType = "lowercase"
)

var allowedRoutingRuleLowercaseTransformationTypeEnumValues = []RoutingRuleLowercaseTransformationType{
	ROUTINGRULELOWERCASETRANSFORMATIONTYPE_LOWERCASE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RoutingRuleLowercaseTransformationType) GetAllowedValues() []RoutingRuleLowercaseTransformationType {
	return allowedRoutingRuleLowercaseTransformationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RoutingRuleLowercaseTransformationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RoutingRuleLowercaseTransformationType(value)
	return nil
}

// NewRoutingRuleLowercaseTransformationTypeFromValue returns a pointer to a valid RoutingRuleLowercaseTransformationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRoutingRuleLowercaseTransformationTypeFromValue(v string) (*RoutingRuleLowercaseTransformationType, error) {
	ev := RoutingRuleLowercaseTransformationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RoutingRuleLowercaseTransformationType: valid values are %v", v, allowedRoutingRuleLowercaseTransformationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RoutingRuleLowercaseTransformationType) IsValid() bool {
	for _, existing := range allowedRoutingRuleLowercaseTransformationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RoutingRuleLowercaseTransformationType value.
func (v RoutingRuleLowercaseTransformationType) Ptr() *RoutingRuleLowercaseTransformationType {
	return &v
}
