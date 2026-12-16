// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleAddTagsTransformationType Indicates that the transformation adds tags to a Page.
type RoutingRuleAddTagsTransformationType string

// List of RoutingRuleAddTagsTransformationType.
const (
	ROUTINGRULEADDTAGSTRANSFORMATIONTYPE_ADD_TAGS RoutingRuleAddTagsTransformationType = "add_tags"
)

var allowedRoutingRuleAddTagsTransformationTypeEnumValues = []RoutingRuleAddTagsTransformationType{
	ROUTINGRULEADDTAGSTRANSFORMATIONTYPE_ADD_TAGS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RoutingRuleAddTagsTransformationType) GetAllowedValues() []RoutingRuleAddTagsTransformationType {
	return allowedRoutingRuleAddTagsTransformationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RoutingRuleAddTagsTransformationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RoutingRuleAddTagsTransformationType(value)
	return nil
}

// NewRoutingRuleAddTagsTransformationTypeFromValue returns a pointer to a valid RoutingRuleAddTagsTransformationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRoutingRuleAddTagsTransformationTypeFromValue(v string) (*RoutingRuleAddTagsTransformationType, error) {
	ev := RoutingRuleAddTagsTransformationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RoutingRuleAddTagsTransformationType: valid values are %v", v, allowedRoutingRuleAddTagsTransformationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RoutingRuleAddTagsTransformationType) IsValid() bool {
	for _, existing := range allowedRoutingRuleAddTagsTransformationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RoutingRuleAddTagsTransformationType value.
func (v RoutingRuleAddTagsTransformationType) Ptr() *RoutingRuleAddTagsTransformationType {
	return &v
}
