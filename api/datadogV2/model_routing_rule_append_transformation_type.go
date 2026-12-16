// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleAppendTransformationType Indicates that the transformation appends text to a Page field.
type RoutingRuleAppendTransformationType string

// List of RoutingRuleAppendTransformationType.
const (
	ROUTINGRULEAPPENDTRANSFORMATIONTYPE_APPEND RoutingRuleAppendTransformationType = "append"
)

var allowedRoutingRuleAppendTransformationTypeEnumValues = []RoutingRuleAppendTransformationType{
	ROUTINGRULEAPPENDTRANSFORMATIONTYPE_APPEND,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RoutingRuleAppendTransformationType) GetAllowedValues() []RoutingRuleAppendTransformationType {
	return allowedRoutingRuleAppendTransformationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RoutingRuleAppendTransformationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RoutingRuleAppendTransformationType(value)
	return nil
}

// NewRoutingRuleAppendTransformationTypeFromValue returns a pointer to a valid RoutingRuleAppendTransformationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRoutingRuleAppendTransformationTypeFromValue(v string) (*RoutingRuleAppendTransformationType, error) {
	ev := RoutingRuleAppendTransformationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RoutingRuleAppendTransformationType: valid values are %v", v, allowedRoutingRuleAppendTransformationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RoutingRuleAppendTransformationType) IsValid() bool {
	for _, existing := range allowedRoutingRuleAppendTransformationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RoutingRuleAppendTransformationType value.
func (v RoutingRuleAppendTransformationType) Ptr() *RoutingRuleAppendTransformationType {
	return &v
}
