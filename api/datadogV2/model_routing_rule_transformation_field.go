// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleTransformationField The Page text field to transform.
type RoutingRuleTransformationField string

// List of RoutingRuleTransformationField.
const (
	ROUTINGRULETRANSFORMATIONFIELD_TITLE       RoutingRuleTransformationField = "title"
	ROUTINGRULETRANSFORMATIONFIELD_DESCRIPTION RoutingRuleTransformationField = "description"
)

var allowedRoutingRuleTransformationFieldEnumValues = []RoutingRuleTransformationField{
	ROUTINGRULETRANSFORMATIONFIELD_TITLE,
	ROUTINGRULETRANSFORMATIONFIELD_DESCRIPTION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RoutingRuleTransformationField) GetAllowedValues() []RoutingRuleTransformationField {
	return allowedRoutingRuleTransformationFieldEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RoutingRuleTransformationField) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RoutingRuleTransformationField(value)
	return nil
}

// NewRoutingRuleTransformationFieldFromValue returns a pointer to a valid RoutingRuleTransformationField
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRoutingRuleTransformationFieldFromValue(v string) (*RoutingRuleTransformationField, error) {
	ev := RoutingRuleTransformationField(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RoutingRuleTransformationField: valid values are %v", v, allowedRoutingRuleTransformationFieldEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RoutingRuleTransformationField) IsValid() bool {
	for _, existing := range allowedRoutingRuleTransformationFieldEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RoutingRuleTransformationField value.
func (v RoutingRuleTransformationField) Ptr() *RoutingRuleTransformationField {
	return &v
}
