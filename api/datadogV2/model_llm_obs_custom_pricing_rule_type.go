// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingRuleType Resource type of a custom pricing rule.
type LLMObsCustomPricingRuleType string

// List of LLMObsCustomPricingRuleType.
const (
	LLMOBSCUSTOMPRICINGRULETYPE_CUSTOM_PRICING_RULES LLMObsCustomPricingRuleType = "custom_pricing_rules"
)

var allowedLLMObsCustomPricingRuleTypeEnumValues = []LLMObsCustomPricingRuleType{
	LLMOBSCUSTOMPRICINGRULETYPE_CUSTOM_PRICING_RULES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LLMObsCustomPricingRuleType) GetAllowedValues() []LLMObsCustomPricingRuleType {
	return allowedLLMObsCustomPricingRuleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LLMObsCustomPricingRuleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LLMObsCustomPricingRuleType(value)
	return nil
}

// NewLLMObsCustomPricingRuleTypeFromValue returns a pointer to a valid LLMObsCustomPricingRuleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLLMObsCustomPricingRuleTypeFromValue(v string) (*LLMObsCustomPricingRuleType, error) {
	ev := LLMObsCustomPricingRuleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LLMObsCustomPricingRuleType: valid values are %v", v, allowedLLMObsCustomPricingRuleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LLMObsCustomPricingRuleType) IsValid() bool {
	for _, existing := range allowedLLMObsCustomPricingRuleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LLMObsCustomPricingRuleType value.
func (v LLMObsCustomPricingRuleType) Ptr() *LLMObsCustomPricingRuleType {
	return &v
}
