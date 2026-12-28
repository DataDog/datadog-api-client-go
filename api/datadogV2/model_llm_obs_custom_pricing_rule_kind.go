// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingRuleKind How the rule prices spans.
// `multiplier_for_model` scales the public rates of one catalog model.
// `multiplier_for_provider` scales the public rates of every catalog model from a provider.
// `custom_catalog_rates` overrides some or all public rates of a catalog model.
// `custom_model` prices a model that is not in the public catalog.
type LLMObsCustomPricingRuleKind string

// List of LLMObsCustomPricingRuleKind.
const (
	LLMOBSCUSTOMPRICINGRULEKIND_MULTIPLIER_FOR_MODEL    LLMObsCustomPricingRuleKind = "multiplier_for_model"
	LLMOBSCUSTOMPRICINGRULEKIND_MULTIPLIER_FOR_PROVIDER LLMObsCustomPricingRuleKind = "multiplier_for_provider"
	LLMOBSCUSTOMPRICINGRULEKIND_CUSTOM_CATALOG_RATES    LLMObsCustomPricingRuleKind = "custom_catalog_rates"
	LLMOBSCUSTOMPRICINGRULEKIND_CUSTOM_MODEL            LLMObsCustomPricingRuleKind = "custom_model"
)

var allowedLLMObsCustomPricingRuleKindEnumValues = []LLMObsCustomPricingRuleKind{
	LLMOBSCUSTOMPRICINGRULEKIND_MULTIPLIER_FOR_MODEL,
	LLMOBSCUSTOMPRICINGRULEKIND_MULTIPLIER_FOR_PROVIDER,
	LLMOBSCUSTOMPRICINGRULEKIND_CUSTOM_CATALOG_RATES,
	LLMOBSCUSTOMPRICINGRULEKIND_CUSTOM_MODEL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LLMObsCustomPricingRuleKind) GetAllowedValues() []LLMObsCustomPricingRuleKind {
	return allowedLLMObsCustomPricingRuleKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LLMObsCustomPricingRuleKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LLMObsCustomPricingRuleKind(value)
	return nil
}

// NewLLMObsCustomPricingRuleKindFromValue returns a pointer to a valid LLMObsCustomPricingRuleKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLLMObsCustomPricingRuleKindFromValue(v string) (*LLMObsCustomPricingRuleKind, error) {
	ev := LLMObsCustomPricingRuleKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LLMObsCustomPricingRuleKind: valid values are %v", v, allowedLLMObsCustomPricingRuleKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LLMObsCustomPricingRuleKind) IsValid() bool {
	for _, existing := range allowedLLMObsCustomPricingRuleKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LLMObsCustomPricingRuleKind value.
func (v LLMObsCustomPricingRuleKind) Ptr() *LLMObsCustomPricingRuleKind {
	return &v
}
