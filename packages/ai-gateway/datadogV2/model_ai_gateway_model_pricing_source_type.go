// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AiGatewayModelPricingSourceType Source type for the pricing configuration.
type AiGatewayModelPricingSourceType string

// List of AiGatewayModelPricingSourceType.
const (
	AIGATEWAYMODELPRICINGSOURCETYPE_CATALOG AiGatewayModelPricingSourceType = "catalog"
	AIGATEWAYMODELPRICINGSOURCETYPE_CUSTOM  AiGatewayModelPricingSourceType = "custom"
)

var allowedAiGatewayModelPricingSourceTypeEnumValues = []AiGatewayModelPricingSourceType{
	AIGATEWAYMODELPRICINGSOURCETYPE_CATALOG,
	AIGATEWAYMODELPRICINGSOURCETYPE_CUSTOM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayModelPricingSourceType) GetAllowedValues() []AiGatewayModelPricingSourceType {
	return allowedAiGatewayModelPricingSourceTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayModelPricingSourceType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayModelPricingSourceType(value)
	return nil
}

// NewAiGatewayModelPricingSourceTypeFromValue returns a pointer to a valid AiGatewayModelPricingSourceType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayModelPricingSourceTypeFromValue(v string) (*AiGatewayModelPricingSourceType, error) {
	ev := AiGatewayModelPricingSourceType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayModelPricingSourceType: valid values are %v", v, allowedAiGatewayModelPricingSourceTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayModelPricingSourceType) IsValid() bool {
	for _, existing := range allowedAiGatewayModelPricingSourceTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayModelPricingSourceType value.
func (v AiGatewayModelPricingSourceType) Ptr() *AiGatewayModelPricingSourceType {
	return &v
}
