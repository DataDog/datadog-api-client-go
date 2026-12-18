// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingServiceTier The provider service tier the rule applies to. Only `standard` is supported.
type LLMObsCustomPricingServiceTier string

// List of LLMObsCustomPricingServiceTier.
const (
	LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD LLMObsCustomPricingServiceTier = "standard"
)

var allowedLLMObsCustomPricingServiceTierEnumValues = []LLMObsCustomPricingServiceTier{
	LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LLMObsCustomPricingServiceTier) GetAllowedValues() []LLMObsCustomPricingServiceTier {
	return allowedLLMObsCustomPricingServiceTierEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LLMObsCustomPricingServiceTier) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LLMObsCustomPricingServiceTier(value)
	return nil
}

// NewLLMObsCustomPricingServiceTierFromValue returns a pointer to a valid LLMObsCustomPricingServiceTier
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLLMObsCustomPricingServiceTierFromValue(v string) (*LLMObsCustomPricingServiceTier, error) {
	ev := LLMObsCustomPricingServiceTier(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LLMObsCustomPricingServiceTier: valid values are %v", v, allowedLLMObsCustomPricingServiceTierEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LLMObsCustomPricingServiceTier) IsValid() bool {
	for _, existing := range allowedLLMObsCustomPricingServiceTierEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LLMObsCustomPricingServiceTier value.
func (v LLMObsCustomPricingServiceTier) Ptr() *LLMObsCustomPricingServiceTier {
	return &v
}
