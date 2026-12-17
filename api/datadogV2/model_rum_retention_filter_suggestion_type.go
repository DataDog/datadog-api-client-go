// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterSuggestionType The resource type for a RUM retention filter suggestion.
type RUMRetentionFilterSuggestionType string

// List of RUMRetentionFilterSuggestionType.
const (
	RUMRETENTIONFILTERSUGGESTIONTYPE_RETENTION_FILTER_SUGGESTIONS RUMRetentionFilterSuggestionType = "retention_filter_suggestions"
)

var allowedRUMRetentionFilterSuggestionTypeEnumValues = []RUMRetentionFilterSuggestionType{
	RUMRETENTIONFILTERSUGGESTIONTYPE_RETENTION_FILTER_SUGGESTIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterSuggestionType) GetAllowedValues() []RUMRetentionFilterSuggestionType {
	return allowedRUMRetentionFilterSuggestionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterSuggestionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterSuggestionType(value)
	return nil
}

// NewRUMRetentionFilterSuggestionTypeFromValue returns a pointer to a valid RUMRetentionFilterSuggestionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterSuggestionTypeFromValue(v string) (*RUMRetentionFilterSuggestionType, error) {
	ev := RUMRetentionFilterSuggestionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterSuggestionType: valid values are %v", v, allowedRUMRetentionFilterSuggestionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterSuggestionType) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterSuggestionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterSuggestionType value.
func (v RUMRetentionFilterSuggestionType) Ptr() *RUMRetentionFilterSuggestionType {
	return &v
}
