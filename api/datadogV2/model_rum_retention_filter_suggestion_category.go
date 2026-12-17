// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterSuggestionCategory The category that the suggestion appears under.
type RUMRetentionFilterSuggestionCategory string

// List of RUMRetentionFilterSuggestionCategory.
const (
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_DYNAMIC_SESSION_SAMPLING RUMRetentionFilterSuggestionCategory = "dynamic-session-sampling"
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_ERRORS                   RUMRetentionFilterSuggestionCategory = "errors"
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_SLOW_PERFORMANCE         RUMRetentionFilterSuggestionCategory = "slow-performance"
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_USER_ACTIVITY            RUMRetentionFilterSuggestionCategory = "user-activity"
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_ADDED_ON_PRODUCTS        RUMRetentionFilterSuggestionCategory = "added-on-products"
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_SPECIFIC_VERSIONS        RUMRetentionFilterSuggestionCategory = "specific-versions"
)

var allowedRUMRetentionFilterSuggestionCategoryEnumValues = []RUMRetentionFilterSuggestionCategory{
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_DYNAMIC_SESSION_SAMPLING,
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_ERRORS,
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_SLOW_PERFORMANCE,
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_USER_ACTIVITY,
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_ADDED_ON_PRODUCTS,
	RUMRETENTIONFILTERSUGGESTIONCATEGORY_SPECIFIC_VERSIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterSuggestionCategory) GetAllowedValues() []RUMRetentionFilterSuggestionCategory {
	return allowedRUMRetentionFilterSuggestionCategoryEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterSuggestionCategory) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterSuggestionCategory(value)
	return nil
}

// NewRUMRetentionFilterSuggestionCategoryFromValue returns a pointer to a valid RUMRetentionFilterSuggestionCategory
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterSuggestionCategoryFromValue(v string) (*RUMRetentionFilterSuggestionCategory, error) {
	ev := RUMRetentionFilterSuggestionCategory(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterSuggestionCategory: valid values are %v", v, allowedRUMRetentionFilterSuggestionCategoryEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterSuggestionCategory) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterSuggestionCategoryEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterSuggestionCategory value.
func (v RUMRetentionFilterSuggestionCategory) Ptr() *RUMRetentionFilterSuggestionCategory {
	return &v
}
