// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingCatalogModelType Resource type of a custom pricing catalog model.
type LLMObsCustomPricingCatalogModelType string

// List of LLMObsCustomPricingCatalogModelType.
const (
	LLMOBSCUSTOMPRICINGCATALOGMODELTYPE_CUSTOM_PRICING_CATALOG_MODELS LLMObsCustomPricingCatalogModelType = "custom_pricing_catalog_models"
)

var allowedLLMObsCustomPricingCatalogModelTypeEnumValues = []LLMObsCustomPricingCatalogModelType{
	LLMOBSCUSTOMPRICINGCATALOGMODELTYPE_CUSTOM_PRICING_CATALOG_MODELS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LLMObsCustomPricingCatalogModelType) GetAllowedValues() []LLMObsCustomPricingCatalogModelType {
	return allowedLLMObsCustomPricingCatalogModelTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LLMObsCustomPricingCatalogModelType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LLMObsCustomPricingCatalogModelType(value)
	return nil
}

// NewLLMObsCustomPricingCatalogModelTypeFromValue returns a pointer to a valid LLMObsCustomPricingCatalogModelType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLLMObsCustomPricingCatalogModelTypeFromValue(v string) (*LLMObsCustomPricingCatalogModelType, error) {
	ev := LLMObsCustomPricingCatalogModelType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LLMObsCustomPricingCatalogModelType: valid values are %v", v, allowedLLMObsCustomPricingCatalogModelTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LLMObsCustomPricingCatalogModelType) IsValid() bool {
	for _, existing := range allowedLLMObsCustomPricingCatalogModelTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LLMObsCustomPricingCatalogModelType value.
func (v LLMObsCustomPricingCatalogModelType) Ptr() *LLMObsCustomPricingCatalogModelType {
	return &v
}
