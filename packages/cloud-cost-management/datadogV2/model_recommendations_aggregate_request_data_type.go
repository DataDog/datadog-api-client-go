// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateRequestDataType Cost recommendations aggregate request resource type.
type RecommendationsAggregateRequestDataType string

// List of RecommendationsAggregateRequestDataType.
const (
	RECOMMENDATIONSAGGREGATEREQUESTDATATYPE_RECOMMENDATIONS_AGGREGATE_REQUEST RecommendationsAggregateRequestDataType = "recommendations_aggregate_request"
)

var allowedRecommendationsAggregateRequestDataTypeEnumValues = []RecommendationsAggregateRequestDataType{
	RECOMMENDATIONSAGGREGATEREQUESTDATATYPE_RECOMMENDATIONS_AGGREGATE_REQUEST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RecommendationsAggregateRequestDataType) GetAllowedValues() []RecommendationsAggregateRequestDataType {
	return allowedRecommendationsAggregateRequestDataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RecommendationsAggregateRequestDataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RecommendationsAggregateRequestDataType(value)
	return nil
}

// NewRecommendationsAggregateRequestDataTypeFromValue returns a pointer to a valid RecommendationsAggregateRequestDataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRecommendationsAggregateRequestDataTypeFromValue(v string) (*RecommendationsAggregateRequestDataType, error) {
	ev := RecommendationsAggregateRequestDataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RecommendationsAggregateRequestDataType: valid values are %v", v, allowedRecommendationsAggregateRequestDataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RecommendationsAggregateRequestDataType) IsValid() bool {
	for _, existing := range allowedRecommendationsAggregateRequestDataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RecommendationsAggregateRequestDataType value.
func (v RecommendationsAggregateRequestDataType) Ptr() *RecommendationsAggregateRequestDataType {
	return &v
}
