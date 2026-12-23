// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingRuleStatus Whether the rule still lines up with the public pricing catalog.
// `active` rules price matching spans. `unmatched` rules name a provider or model that is no
// longer in the catalog. The rule is kept, but no span resolves to it.
// `custom_model` rules don't depend on the catalog, so they are always `active`.
type LLMObsCustomPricingRuleStatus string

// List of LLMObsCustomPricingRuleStatus.
const (
	LLMOBSCUSTOMPRICINGRULESTATUS_ACTIVE    LLMObsCustomPricingRuleStatus = "active"
	LLMOBSCUSTOMPRICINGRULESTATUS_UNMATCHED LLMObsCustomPricingRuleStatus = "unmatched"
)

var allowedLLMObsCustomPricingRuleStatusEnumValues = []LLMObsCustomPricingRuleStatus{
	LLMOBSCUSTOMPRICINGRULESTATUS_ACTIVE,
	LLMOBSCUSTOMPRICINGRULESTATUS_UNMATCHED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LLMObsCustomPricingRuleStatus) GetAllowedValues() []LLMObsCustomPricingRuleStatus {
	return allowedLLMObsCustomPricingRuleStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LLMObsCustomPricingRuleStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LLMObsCustomPricingRuleStatus(value)
	return nil
}

// NewLLMObsCustomPricingRuleStatusFromValue returns a pointer to a valid LLMObsCustomPricingRuleStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLLMObsCustomPricingRuleStatusFromValue(v string) (*LLMObsCustomPricingRuleStatus, error) {
	ev := LLMObsCustomPricingRuleStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LLMObsCustomPricingRuleStatus: valid values are %v", v, allowedLLMObsCustomPricingRuleStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LLMObsCustomPricingRuleStatus) IsValid() bool {
	for _, existing := range allowedLLMObsCustomPricingRuleStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LLMObsCustomPricingRuleStatus value.
func (v LLMObsCustomPricingRuleStatus) Ptr() *LLMObsCustomPricingRuleStatus {
	return &v
}
