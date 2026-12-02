// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterRecommendationSource Whether the recommendation is static or based on the application's RUM data.
type RUMRetentionFilterRecommendationSource string

// List of RUMRetentionFilterRecommendationSource.
const (
	RUMRETENTIONFILTERRECOMMENDATIONSOURCE_STATIC  RUMRetentionFilterRecommendationSource = "static"
	RUMRETENTIONFILTERRECOMMENDATIONSOURCE_DYNAMIC RUMRetentionFilterRecommendationSource = "dynamic"
)

var allowedRUMRetentionFilterRecommendationSourceEnumValues = []RUMRetentionFilterRecommendationSource{
	RUMRETENTIONFILTERRECOMMENDATIONSOURCE_STATIC,
	RUMRETENTIONFILTERRECOMMENDATIONSOURCE_DYNAMIC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMRetentionFilterRecommendationSource) GetAllowedValues() []RUMRetentionFilterRecommendationSource {
	return allowedRUMRetentionFilterRecommendationSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMRetentionFilterRecommendationSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMRetentionFilterRecommendationSource(value)
	return nil
}

// NewRUMRetentionFilterRecommendationSourceFromValue returns a pointer to a valid RUMRetentionFilterRecommendationSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMRetentionFilterRecommendationSourceFromValue(v string) (*RUMRetentionFilterRecommendationSource, error) {
	ev := RUMRetentionFilterRecommendationSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMRetentionFilterRecommendationSource: valid values are %v", v, allowedRUMRetentionFilterRecommendationSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMRetentionFilterRecommendationSource) IsValid() bool {
	for _, existing := range allowedRUMRetentionFilterRecommendationSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMRetentionFilterRecommendationSource value.
func (v RUMRetentionFilterRecommendationSource) Ptr() *RUMRetentionFilterRecommendationSource {
	return &v
}
