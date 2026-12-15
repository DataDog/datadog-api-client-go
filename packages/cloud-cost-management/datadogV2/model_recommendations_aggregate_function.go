// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateFunction Aggregation to compute. `cardinality` counts distinct values; `pc75` to `pc99` are percentiles.
type RecommendationsAggregateFunction string

// List of RecommendationsAggregateFunction.
const (
	RECOMMENDATIONSAGGREGATEFUNCTION_COUNT         RecommendationsAggregateFunction = "count"
	RECOMMENDATIONSAGGREGATEFUNCTION_CARDINALITY   RecommendationsAggregateFunction = "cardinality"
	RECOMMENDATIONSAGGREGATEFUNCTION_SUM           RecommendationsAggregateFunction = "sum"
	RECOMMENDATIONSAGGREGATEFUNCTION_AVG           RecommendationsAggregateFunction = "avg"
	RECOMMENDATIONSAGGREGATEFUNCTION_MIN           RecommendationsAggregateFunction = "min"
	RECOMMENDATIONSAGGREGATEFUNCTION_MAX           RecommendationsAggregateFunction = "max"
	RECOMMENDATIONSAGGREGATEFUNCTION_MEDIAN        RecommendationsAggregateFunction = "median"
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_75 RecommendationsAggregateFunction = "pc75"
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_90 RecommendationsAggregateFunction = "pc90"
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_95 RecommendationsAggregateFunction = "pc95"
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_98 RecommendationsAggregateFunction = "pc98"
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_99 RecommendationsAggregateFunction = "pc99"
)

var allowedRecommendationsAggregateFunctionEnumValues = []RecommendationsAggregateFunction{
	RECOMMENDATIONSAGGREGATEFUNCTION_COUNT,
	RECOMMENDATIONSAGGREGATEFUNCTION_CARDINALITY,
	RECOMMENDATIONSAGGREGATEFUNCTION_SUM,
	RECOMMENDATIONSAGGREGATEFUNCTION_AVG,
	RECOMMENDATIONSAGGREGATEFUNCTION_MIN,
	RECOMMENDATIONSAGGREGATEFUNCTION_MAX,
	RECOMMENDATIONSAGGREGATEFUNCTION_MEDIAN,
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_75,
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_90,
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_95,
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_98,
	RECOMMENDATIONSAGGREGATEFUNCTION_PERCENTILE_99,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RecommendationsAggregateFunction) GetAllowedValues() []RecommendationsAggregateFunction {
	return allowedRecommendationsAggregateFunctionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RecommendationsAggregateFunction) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RecommendationsAggregateFunction(value)
	return nil
}

// NewRecommendationsAggregateFunctionFromValue returns a pointer to a valid RecommendationsAggregateFunction
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRecommendationsAggregateFunctionFromValue(v string) (*RecommendationsAggregateFunction, error) {
	ev := RecommendationsAggregateFunction(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RecommendationsAggregateFunction: valid values are %v", v, allowedRecommendationsAggregateFunctionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RecommendationsAggregateFunction) IsValid() bool {
	for _, existing := range allowedRecommendationsAggregateFunctionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RecommendationsAggregateFunction value.
func (v RecommendationsAggregateFunction) Ptr() *RecommendationsAggregateFunction {
	return &v
}
