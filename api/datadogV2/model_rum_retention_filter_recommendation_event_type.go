// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterRecommendationEventType The RUM event type that the suggested filter applies to.
type RUMRetentionFilterRecommendationEventType string

// List of RUMRetentionFilterRecommendationEventType.
const (
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_SESSION   RUMRetentionFilterRecommendationEventType = "session"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_VIEW      RUMRetentionFilterRecommendationEventType = "view"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_ACTION    RUMRetentionFilterRecommendationEventType = "action"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_ERROR     RUMRetentionFilterRecommendationEventType = "error"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_RESOURCE  RUMRetentionFilterRecommendationEventType = "resource"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_LONG_TASK RUMRetentionFilterRecommendationEventType = "long_task"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_VITAL     RUMRetentionFilterRecommendationEventType = "vital"
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_OPERATION RUMRetentionFilterRecommendationEventType = "operation"
)

var allowedRUMRetentionFilterRecommendationEventTypeEnumValues = []RUMRetentionFilterRecommendationEventType{
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_SESSION,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_VIEW,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_ACTION,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_ERROR,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_RESOURCE,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_LONG_TASK,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_VITAL,
	RUMRETENTIONFILTERRECOMMENDATIONEVENTTYPE_OPERATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterRecommendationEventType) GetAllowedValues() []RUMRetentionFilterRecommendationEventType {
	return allowedRUMRetentionFilterRecommendationEventTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterRecommendationEventType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterRecommendationEventType(value)
	return nil
}

// NewRUMRetentionFilterRecommendationEventTypeFromValue returns a pointer to a valid RUMRetentionFilterRecommendationEventType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterRecommendationEventTypeFromValue(v string) (*RUMRetentionFilterRecommendationEventType, error) {
	ev := RUMRetentionFilterRecommendationEventType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterRecommendationEventType: valid values are %v", v, allowedRUMRetentionFilterRecommendationEventTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterRecommendationEventType) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterRecommendationEventTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterRecommendationEventType value.
func (v RUMRetentionFilterRecommendationEventType) Ptr() *RUMRetentionFilterRecommendationEventType {
	return &v
}
