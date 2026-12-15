// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateComputeType `total` returns one value per bucket. `timeseries` returns one point per `interval`. Defaults to
// `timeseries` when the time range holds more than one generation or `interval` is set, and to
// `total` otherwise.
type RecommendationsAggregateComputeType string

// List of RecommendationsAggregateComputeType.
const (
	RECOMMENDATIONSAGGREGATECOMPUTETYPE_TOTAL      RecommendationsAggregateComputeType = "total"
	RECOMMENDATIONSAGGREGATECOMPUTETYPE_TIMESERIES RecommendationsAggregateComputeType = "timeseries"
)

var allowedRecommendationsAggregateComputeTypeEnumValues = []RecommendationsAggregateComputeType{
	RECOMMENDATIONSAGGREGATECOMPUTETYPE_TOTAL,
	RECOMMENDATIONSAGGREGATECOMPUTETYPE_TIMESERIES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RecommendationsAggregateComputeType) GetAllowedValues() []RecommendationsAggregateComputeType {
	return allowedRecommendationsAggregateComputeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RecommendationsAggregateComputeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RecommendationsAggregateComputeType(value)
	return nil
}

// NewRecommendationsAggregateComputeTypeFromValue returns a pointer to a valid RecommendationsAggregateComputeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRecommendationsAggregateComputeTypeFromValue(v string) (*RecommendationsAggregateComputeType, error) {
	ev := RecommendationsAggregateComputeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RecommendationsAggregateComputeType: valid values are %v", v, allowedRecommendationsAggregateComputeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RecommendationsAggregateComputeType) IsValid() bool {
	for _, existing := range allowedRecommendationsAggregateComputeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RecommendationsAggregateComputeType value.
func (v RecommendationsAggregateComputeType) Ptr() *RecommendationsAggregateComputeType {
	return &v
}
