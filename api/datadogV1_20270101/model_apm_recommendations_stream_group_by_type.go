// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApmRecommendationsStreamGroupByType Type discriminator.
type ApmRecommendationsStreamGroupByType string

// List of ApmRecommendationsStreamGroupByType.
const (
	APMRECOMMENDATIONSSTREAMGROUPBYTYPE_CUSTOM_SERVICE_TAG ApmRecommendationsStreamGroupByType = "custom_service_tag"
)

var allowedApmRecommendationsStreamGroupByTypeEnumValues = []ApmRecommendationsStreamGroupByType{
	APMRECOMMENDATIONSSTREAMGROUPBYTYPE_CUSTOM_SERVICE_TAG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ApmRecommendationsStreamGroupByType) GetAllowedValues() []ApmRecommendationsStreamGroupByType {
	return allowedApmRecommendationsStreamGroupByTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ApmRecommendationsStreamGroupByType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ApmRecommendationsStreamGroupByType(value)
	return nil
}

// NewApmRecommendationsStreamGroupByTypeFromValue returns a pointer to a valid ApmRecommendationsStreamGroupByType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewApmRecommendationsStreamGroupByTypeFromValue(v string) (*ApmRecommendationsStreamGroupByType, error) {
	ev := ApmRecommendationsStreamGroupByType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ApmRecommendationsStreamGroupByType: valid values are %v", v, allowedApmRecommendationsStreamGroupByTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ApmRecommendationsStreamGroupByType) IsValid() bool {
	for _, existing := range allowedApmRecommendationsStreamGroupByTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApmRecommendationsStreamGroupByType value.
func (v ApmRecommendationsStreamGroupByType) Ptr() *ApmRecommendationsStreamGroupByType {
	return &v
}
