// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterSuggestionSource How the suggestion was generated. A `static` suggestion comes from a predefined set.
// A `dynamic` suggestion is based on the application's RUM data.
// An `edit` suggestion recommends changing the retention rate of an existing filter when one is available.
type RUMRetentionFilterSuggestionSource string

// List of RUMRetentionFilterSuggestionSource.
const (
	RUMRETENTIONFILTERSUGGESTIONSOURCE_STATIC  RUMRetentionFilterSuggestionSource = "static"
	RUMRETENTIONFILTERSUGGESTIONSOURCE_DYNAMIC RUMRetentionFilterSuggestionSource = "dynamic"
	RUMRETENTIONFILTERSUGGESTIONSOURCE_EDIT    RUMRetentionFilterSuggestionSource = "edit"
)

var allowedRUMRetentionFilterSuggestionSourceEnumValues = []RUMRetentionFilterSuggestionSource{
	RUMRETENTIONFILTERSUGGESTIONSOURCE_STATIC,
	RUMRETENTIONFILTERSUGGESTIONSOURCE_DYNAMIC,
	RUMRETENTIONFILTERSUGGESTIONSOURCE_EDIT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterSuggestionSource) GetAllowedValues() []RUMRetentionFilterSuggestionSource {
	return allowedRUMRetentionFilterSuggestionSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterSuggestionSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterSuggestionSource(value)
	return nil
}

// NewRUMRetentionFilterSuggestionSourceFromValue returns a pointer to a valid RUMRetentionFilterSuggestionSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterSuggestionSourceFromValue(v string) (*RUMRetentionFilterSuggestionSource, error) {
	ev := RUMRetentionFilterSuggestionSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterSuggestionSource: valid values are %v", v, allowedRUMRetentionFilterSuggestionSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterSuggestionSource) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterSuggestionSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterSuggestionSource value.
func (v RUMRetentionFilterSuggestionSource) Ptr() *RUMRetentionFilterSuggestionSource {
	return &v
}
