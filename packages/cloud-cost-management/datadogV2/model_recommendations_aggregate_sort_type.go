// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateSortType `alphabetical` orders by the field's value; `measure` orders by one of the request's computes.
type RecommendationsAggregateSortType string

// List of RecommendationsAggregateSortType.
const (
	RECOMMENDATIONSAGGREGATESORTTYPE_ALPHABETICAL RecommendationsAggregateSortType = "alphabetical"
	RECOMMENDATIONSAGGREGATESORTTYPE_MEASURE      RecommendationsAggregateSortType = "measure"
)

var allowedRecommendationsAggregateSortTypeEnumValues = []RecommendationsAggregateSortType{
	RECOMMENDATIONSAGGREGATESORTTYPE_ALPHABETICAL,
	RECOMMENDATIONSAGGREGATESORTTYPE_MEASURE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RecommendationsAggregateSortType) GetAllowedValues() []RecommendationsAggregateSortType {
	return allowedRecommendationsAggregateSortTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RecommendationsAggregateSortType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RecommendationsAggregateSortType(value)
	return nil
}

// NewRecommendationsAggregateSortTypeFromValue returns a pointer to a valid RecommendationsAggregateSortType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRecommendationsAggregateSortTypeFromValue(v string) (*RecommendationsAggregateSortType, error) {
	ev := RecommendationsAggregateSortType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RecommendationsAggregateSortType: valid values are %v", v, allowedRecommendationsAggregateSortTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RecommendationsAggregateSortType) IsValid() bool {
	for _, existing := range allowedRecommendationsAggregateSortTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RecommendationsAggregateSortType value.
func (v RecommendationsAggregateSortType) Ptr() *RecommendationsAggregateSortType {
	return &v
}
