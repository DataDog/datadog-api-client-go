// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationType The JSON:API resource type for a node pool recommendation.
type ClusterAutoscalingRecommendationType string

// List of ClusterAutoscalingRecommendationType.
const (
	CLUSTERAUTOSCALINGRECOMMENDATIONTYPE_RECOMMENDATION ClusterAutoscalingRecommendationType = "recommendation"
)

var allowedClusterAutoscalingRecommendationTypeEnumValues = []ClusterAutoscalingRecommendationType{
	CLUSTERAUTOSCALINGRECOMMENDATIONTYPE_RECOMMENDATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ClusterAutoscalingRecommendationType) GetAllowedValues() []ClusterAutoscalingRecommendationType {
	return allowedClusterAutoscalingRecommendationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ClusterAutoscalingRecommendationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ClusterAutoscalingRecommendationType(value)
	return nil
}

// NewClusterAutoscalingRecommendationTypeFromValue returns a pointer to a valid ClusterAutoscalingRecommendationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewClusterAutoscalingRecommendationTypeFromValue(v string) (*ClusterAutoscalingRecommendationType, error) {
	ev := ClusterAutoscalingRecommendationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ClusterAutoscalingRecommendationType: valid values are %v", v, allowedClusterAutoscalingRecommendationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ClusterAutoscalingRecommendationType) IsValid() bool {
	for _, existing := range allowedClusterAutoscalingRecommendationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClusterAutoscalingRecommendationType value.
func (v ClusterAutoscalingRecommendationType) Ptr() *ClusterAutoscalingRecommendationType {
	return &v
}
