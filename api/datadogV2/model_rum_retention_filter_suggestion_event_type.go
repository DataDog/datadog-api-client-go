// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterSuggestionEventType The RUM event type that the suggested filter applies to.
type RUMRetentionFilterSuggestionEventType string

// List of RUMRetentionFilterSuggestionEventType.
const (
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_SESSION   RUMRetentionFilterSuggestionEventType = "session"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_VIEW      RUMRetentionFilterSuggestionEventType = "view"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_ACTION    RUMRetentionFilterSuggestionEventType = "action"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_ERROR     RUMRetentionFilterSuggestionEventType = "error"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_RESOURCE  RUMRetentionFilterSuggestionEventType = "resource"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_LONG_TASK RUMRetentionFilterSuggestionEventType = "long_task"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_VITAL     RUMRetentionFilterSuggestionEventType = "vital"
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_OPERATION RUMRetentionFilterSuggestionEventType = "operation"
)

var allowedRUMRetentionFilterSuggestionEventTypeEnumValues = []RUMRetentionFilterSuggestionEventType{
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_SESSION,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_VIEW,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_ACTION,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_ERROR,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_RESOURCE,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_LONG_TASK,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_VITAL,
	RUMRETENTIONFILTERSUGGESTIONEVENTTYPE_OPERATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterSuggestionEventType) GetAllowedValues() []RUMRetentionFilterSuggestionEventType {
	return allowedRUMRetentionFilterSuggestionEventTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterSuggestionEventType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterSuggestionEventType(value)
	return nil
}

// NewRUMRetentionFilterSuggestionEventTypeFromValue returns a pointer to a valid RUMRetentionFilterSuggestionEventType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterSuggestionEventTypeFromValue(v string) (*RUMRetentionFilterSuggestionEventType, error) {
	ev := RUMRetentionFilterSuggestionEventType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterSuggestionEventType: valid values are %v", v, allowedRUMRetentionFilterSuggestionEventTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterSuggestionEventType) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterSuggestionEventTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterSuggestionEventType value.
func (v RUMRetentionFilterSuggestionEventType) Ptr() *RUMRetentionFilterSuggestionEventType {
	return &v
}
