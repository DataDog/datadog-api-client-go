// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterRecommendationType The resource type for a RUM retention filter recommendation.
type RUMRetentionFilterRecommendationType string

// List of RUMRetentionFilterRecommendationType.
const (
	RUMRETENTIONFILTERRECOMMENDATIONTYPE_RUM_RETENTION_FILTER_RECOMMENDATION RUMRetentionFilterRecommendationType = "rum_retention_filter_recommendation"
)

var allowedRUMRetentionFilterRecommendationTypeEnumValues = []RUMRetentionFilterRecommendationType{
	RUMRETENTIONFILTERRECOMMENDATIONTYPE_RUM_RETENTION_FILTER_RECOMMENDATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterRecommendationType) GetAllowedValues() []RUMRetentionFilterRecommendationType {
	return allowedRUMRetentionFilterRecommendationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterRecommendationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterRecommendationType(value)
	return nil
}

// NewRUMRetentionFilterRecommendationTypeFromValue returns a pointer to a valid RUMRetentionFilterRecommendationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterRecommendationTypeFromValue(v string) (*RUMRetentionFilterRecommendationType, error) {
	ev := RUMRetentionFilterRecommendationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterRecommendationType: valid values are %v", v, allowedRUMRetentionFilterRecommendationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterRecommendationType) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterRecommendationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterRecommendationType value.
func (v RUMRetentionFilterRecommendationType) Ptr() *RUMRetentionFilterRecommendationType {
	return &v
}
