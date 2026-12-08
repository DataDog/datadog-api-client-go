// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterRecommendationCategory The category in which the recommendation is displayed.
type RUMRetentionFilterRecommendationCategory string

// List of RUMRetentionFilterRecommendationCategory.
const (
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_DYNAMIC_SESSION_SAMPLING RUMRetentionFilterRecommendationCategory = "dynamic-session-sampling"
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_ERRORS                   RUMRetentionFilterRecommendationCategory = "errors"
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_SLOW_PERFORMANCE         RUMRetentionFilterRecommendationCategory = "slow-performance"
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_USER_ACTIVITY            RUMRetentionFilterRecommendationCategory = "user-activity"
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_ADDED_ON_PRODUCTS        RUMRetentionFilterRecommendationCategory = "added-on-products"
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_SPECIFIC_VERSIONS        RUMRetentionFilterRecommendationCategory = "specific-versions"
)

var allowedRUMRetentionFilterRecommendationCategoryEnumValues = []RUMRetentionFilterRecommendationCategory{
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_DYNAMIC_SESSION_SAMPLING,
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_ERRORS,
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_SLOW_PERFORMANCE,
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_USER_ACTIVITY,
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_ADDED_ON_PRODUCTS,
	RUMRETENTIONFILTERRECOMMENDATIONCATEGORY_SPECIFIC_VERSIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterRecommendationCategory) GetAllowedValues() []RUMRetentionFilterRecommendationCategory {
	return allowedRUMRetentionFilterRecommendationCategoryEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterRecommendationCategory) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterRecommendationCategory(value)
	return nil
}

// NewRUMRetentionFilterRecommendationCategoryFromValue returns a pointer to a valid RUMRetentionFilterRecommendationCategory
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterRecommendationCategoryFromValue(v string) (*RUMRetentionFilterRecommendationCategory, error) {
	ev := RUMRetentionFilterRecommendationCategory(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterRecommendationCategory: valid values are %v", v, allowedRUMRetentionFilterRecommendationCategoryEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterRecommendationCategory) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterRecommendationCategoryEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterRecommendationCategory value.
func (v RUMRetentionFilterRecommendationCategory) Ptr() *RUMRetentionFilterRecommendationCategory {
	return &v
}
