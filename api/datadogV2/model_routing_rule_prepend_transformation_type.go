// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRulePrependTransformationType Indicates that the transformation prepends text to a Page field.
type RoutingRulePrependTransformationType string

// List of RoutingRulePrependTransformationType.
const (
	ROUTINGRULEPREPENDTRANSFORMATIONTYPE_PREPEND RoutingRulePrependTransformationType = "prepend"
)

var allowedRoutingRulePrependTransformationTypeEnumValues = []RoutingRulePrependTransformationType{
	ROUTINGRULEPREPENDTRANSFORMATIONTYPE_PREPEND,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RoutingRulePrependTransformationType) GetAllowedValues() []RoutingRulePrependTransformationType {
	return allowedRoutingRulePrependTransformationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RoutingRulePrependTransformationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RoutingRulePrependTransformationType(value)
	return nil
}

// NewRoutingRulePrependTransformationTypeFromValue returns a pointer to a valid RoutingRulePrependTransformationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRoutingRulePrependTransformationTypeFromValue(v string) (*RoutingRulePrependTransformationType, error) {
	ev := RoutingRulePrependTransformationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RoutingRulePrependTransformationType: valid values are %v", v, allowedRoutingRulePrependTransformationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RoutingRulePrependTransformationType) IsValid() bool {
	for _, existing := range allowedRoutingRulePrependTransformationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RoutingRulePrependTransformationType value.
func (v RoutingRulePrependTransformationType) Ptr() *RoutingRulePrependTransformationType {
	return &v
}
