// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingCatalogModelAttributes A public catalog model's rates, with the organization's rules that apply to it.
type LLMObsCustomPricingCatalogModelAttributes struct {
	// The catalog model ID, in the catalog's casing.
	ModelId string `json:"model_id"`
	// An organization rule that applies to a catalog model, or `null` if there is none.
	ModelRule NullableLLMObsCustomPricingCatalogRule `json:"model_rule"`
	// The catalog provider ID.
	ProviderId string `json:"provider_id"`
	// The provider's display name.
	ProviderName string `json:"provider_name"`
	// An organization rule that applies to a catalog model, or `null` if there is none.
	ProviderRule NullableLLMObsCustomPricingCatalogRule `json:"provider_rule"`
	// The model's public pricing tiers, in increasing `min_input_tokens` order.
	Tiers []LLMObsCustomPricingCatalogTier `json:"tiers"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingCatalogModelAttributes instantiates a new LLMObsCustomPricingCatalogModelAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingCatalogModelAttributes(modelId string, modelRule NullableLLMObsCustomPricingCatalogRule, providerId string, providerName string, providerRule NullableLLMObsCustomPricingCatalogRule, tiers []LLMObsCustomPricingCatalogTier) *LLMObsCustomPricingCatalogModelAttributes {
	this := LLMObsCustomPricingCatalogModelAttributes{}
	this.ModelId = modelId
	this.ModelRule = modelRule
	this.ProviderId = providerId
	this.ProviderName = providerName
	this.ProviderRule = providerRule
	this.Tiers = tiers
	return &this
}

// NewLLMObsCustomPricingCatalogModelAttributesWithDefaults instantiates a new LLMObsCustomPricingCatalogModelAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingCatalogModelAttributesWithDefaults() *LLMObsCustomPricingCatalogModelAttributes {
	this := LLMObsCustomPricingCatalogModelAttributes{}
	return &this
}

// GetModelId returns the ModelId field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetModelId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ModelId
}

// GetModelIdOk returns a tuple with the ModelId field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetModelIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModelId, true
}

// SetModelId sets field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) SetModelId(v string) {
	o.ModelId = v
}

// GetModelRule returns the ModelRule field value.
// If the value is explicit nil, the zero value for LLMObsCustomPricingCatalogRule will be returned.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetModelRule() LLMObsCustomPricingCatalogRule {
	if o == nil || o.ModelRule.Get() == nil {
		var ret LLMObsCustomPricingCatalogRule
		return ret
	}
	return *o.ModelRule.Get()
}

// GetModelRuleOk returns a tuple with the ModelRule field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetModelRuleOk() (*LLMObsCustomPricingCatalogRule, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelRule.Get(), o.ModelRule.IsSet()
}

// SetModelRule sets field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) SetModelRule(v LLMObsCustomPricingCatalogRule) {
	o.ModelRule.Set(&v)
}

// GetProviderId returns the ProviderId field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetProviderId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetProviderIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderId, true
}

// SetProviderId sets field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) SetProviderId(v string) {
	o.ProviderId = v
}

// GetProviderName returns the ProviderName field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) SetProviderName(v string) {
	o.ProviderName = v
}

// GetProviderRule returns the ProviderRule field value.
// If the value is explicit nil, the zero value for LLMObsCustomPricingCatalogRule will be returned.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetProviderRule() LLMObsCustomPricingCatalogRule {
	if o == nil || o.ProviderRule.Get() == nil {
		var ret LLMObsCustomPricingCatalogRule
		return ret
	}
	return *o.ProviderRule.Get()
}

// GetProviderRuleOk returns a tuple with the ProviderRule field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetProviderRuleOk() (*LLMObsCustomPricingCatalogRule, bool) {
	if o == nil {
		return nil, false
	}
	return o.ProviderRule.Get(), o.ProviderRule.IsSet()
}

// SetProviderRule sets field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) SetProviderRule(v LLMObsCustomPricingCatalogRule) {
	o.ProviderRule.Set(&v)
}

// GetTiers returns the Tiers field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetTiers() []LLMObsCustomPricingCatalogTier {
	if o == nil {
		var ret []LLMObsCustomPricingCatalogTier
		return ret
	}
	return o.Tiers
}

// GetTiersOk returns a tuple with the Tiers field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogModelAttributes) GetTiersOk() (*[]LLMObsCustomPricingCatalogTier, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tiers, true
}

// SetTiers sets field value.
func (o *LLMObsCustomPricingCatalogModelAttributes) SetTiers(v []LLMObsCustomPricingCatalogTier) {
	o.Tiers = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingCatalogModelAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["model_id"] = o.ModelId
	toSerialize["model_rule"] = o.ModelRule.Get()
	toSerialize["provider_id"] = o.ProviderId
	toSerialize["provider_name"] = o.ProviderName
	toSerialize["provider_rule"] = o.ProviderRule.Get()
	toSerialize["tiers"] = o.Tiers

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingCatalogModelAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ModelId      *string                                `json:"model_id"`
		ModelRule    NullableLLMObsCustomPricingCatalogRule `json:"model_rule"`
		ProviderId   *string                                `json:"provider_id"`
		ProviderName *string                                `json:"provider_name"`
		ProviderRule NullableLLMObsCustomPricingCatalogRule `json:"provider_rule"`
		Tiers        *[]LLMObsCustomPricingCatalogTier      `json:"tiers"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ModelId == nil {
		return fmt.Errorf("required field model_id missing")
	}
	if !all.ModelRule.IsSet() {
		return fmt.Errorf("required field model_rule missing")
	}
	if all.ProviderId == nil {
		return fmt.Errorf("required field provider_id missing")
	}
	if all.ProviderName == nil {
		return fmt.Errorf("required field provider_name missing")
	}
	if !all.ProviderRule.IsSet() {
		return fmt.Errorf("required field provider_rule missing")
	}
	if all.Tiers == nil {
		return fmt.Errorf("required field tiers missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"model_id", "model_rule", "provider_id", "provider_name", "provider_rule", "tiers"})
	} else {
		return err
	}
	o.ModelId = *all.ModelId
	o.ModelRule = all.ModelRule
	o.ProviderId = *all.ProviderId
	o.ProviderName = *all.ProviderName
	o.ProviderRule = all.ProviderRule
	o.Tiers = *all.Tiers

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
