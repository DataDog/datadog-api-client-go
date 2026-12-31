// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AugmentedQueryJoinConditionAugmentAttributeNormalization Augmented Query Join Condition Augment Attribute Normalization.
type AugmentedQueryJoinConditionAugmentAttributeNormalization string

// List of AugmentedQueryJoinConditionAugmentAttributeNormalization.
const (
	AUGMENTEDQUERYJOINCONDITIONAUGMENTATTRIBUTENORMALIZATION_METRIC_TAG AugmentedQueryJoinConditionAugmentAttributeNormalization = "metric_tag"
)

var allowedAugmentedQueryJoinConditionAugmentAttributeNormalizationEnumValues = []AugmentedQueryJoinConditionAugmentAttributeNormalization{
	AUGMENTEDQUERYJOINCONDITIONAUGMENTATTRIBUTENORMALIZATION_METRIC_TAG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AugmentedQueryJoinConditionAugmentAttributeNormalization) GetAllowedValues() []AugmentedQueryJoinConditionAugmentAttributeNormalization {
	return allowedAugmentedQueryJoinConditionAugmentAttributeNormalizationEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AugmentedQueryJoinConditionAugmentAttributeNormalization) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AugmentedQueryJoinConditionAugmentAttributeNormalization(value)
	return nil
}

// NewAugmentedQueryJoinConditionAugmentAttributeNormalizationFromValue returns a pointer to a valid AugmentedQueryJoinConditionAugmentAttributeNormalization
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAugmentedQueryJoinConditionAugmentAttributeNormalizationFromValue(v string) (*AugmentedQueryJoinConditionAugmentAttributeNormalization, error) {
	ev := AugmentedQueryJoinConditionAugmentAttributeNormalization(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AugmentedQueryJoinConditionAugmentAttributeNormalization: valid values are %v", v, allowedAugmentedQueryJoinConditionAugmentAttributeNormalizationEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AugmentedQueryJoinConditionAugmentAttributeNormalization) IsValid() bool {
	for _, existing := range allowedAugmentedQueryJoinConditionAugmentAttributeNormalizationEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AugmentedQueryJoinConditionAugmentAttributeNormalization value.
func (v AugmentedQueryJoinConditionAugmentAttributeNormalization) Ptr() *AugmentedQueryJoinConditionAugmentAttributeNormalization {
	return &v
}
