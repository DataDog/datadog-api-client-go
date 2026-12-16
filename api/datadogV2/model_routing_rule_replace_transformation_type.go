// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleReplaceTransformationType Indicates that the transformation replaces a Page text field.
type RoutingRuleReplaceTransformationType string

// List of RoutingRuleReplaceTransformationType.
const (
	ROUTINGRULEREPLACETRANSFORMATIONTYPE_REPLACE RoutingRuleReplaceTransformationType = "replace"
)

var allowedRoutingRuleReplaceTransformationTypeEnumValues = []RoutingRuleReplaceTransformationType{
	ROUTINGRULEREPLACETRANSFORMATIONTYPE_REPLACE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RoutingRuleReplaceTransformationType) GetAllowedValues() []RoutingRuleReplaceTransformationType {
	return allowedRoutingRuleReplaceTransformationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RoutingRuleReplaceTransformationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RoutingRuleReplaceTransformationType(value)
	return nil
}

// NewRoutingRuleReplaceTransformationTypeFromValue returns a pointer to a valid RoutingRuleReplaceTransformationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRoutingRuleReplaceTransformationTypeFromValue(v string) (*RoutingRuleReplaceTransformationType, error) {
	ev := RoutingRuleReplaceTransformationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RoutingRuleReplaceTransformationType: valid values are %v", v, allowedRoutingRuleReplaceTransformationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RoutingRuleReplaceTransformationType) IsValid() bool {
	for _, existing := range allowedRoutingRuleReplaceTransformationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RoutingRuleReplaceTransformationType value.
func (v RoutingRuleReplaceTransformationType) Ptr() *RoutingRuleReplaceTransformationType {
	return &v
}
