// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingRuleCreateAttributes Attributes of a new custom pricing rule. Rate fields are in USD per 1M tokens (`*_mtok`)
// or USD per 1,000 calls (`*_kcall`), between 0 and 5000. A rate left out isn't set by the rule,
// so spans fall back to the next matching rule or the public rate.
type LLMObsCustomPricingRuleCreateAttributes struct {
	// Whether the multiplier also applies to tool call rates. Only allowed on multiplier rules.
	AppliesToTools *bool `json:"applies_to_tools,omitempty"`
	// Cached audio input rate, in USD per 1M tokens.
	CacheAudioReadMtok datadog.NullableFloat64 `json:"cache_audio_read_mtok,omitempty"`
	// Cached image input rate, in USD per 1M tokens.
	CacheImageReadMtok datadog.NullableFloat64 `json:"cache_image_read_mtok,omitempty"`
	// Cache-read input rate, in USD per 1M tokens.
	CacheReadInputMtok datadog.NullableFloat64 `json:"cache_read_input_mtok,omitempty"`
	// Cache-write input rate, in USD per 1M tokens.
	CacheWriteMtok datadog.NullableFloat64 `json:"cache_write_mtok,omitempty"`
	// Long-context tiers, in strictly increasing `min_input_tokens` order. At most 10 tiers.
	// Only allowed on `custom_catalog_rates` and `custom_model` rules.
	ExtraTiers []LLMObsCustomPricingTier `json:"extra_tiers,omitempty"`
	// Audio input rate, in USD per 1M tokens.
	InputAudioMtok datadog.NullableFloat64 `json:"input_audio_mtok,omitempty"`
	// Image input rate, in USD per 1M tokens.
	InputImageMtok datadog.NullableFloat64 `json:"input_image_mtok,omitempty"`
	// The model ID, stored lowercase. Required on every rule type except `multiplier_for_provider`,
	// where it must not be set. Catalog rules must name a model in the public catalog.
	// A `custom_model` rule must not use the ID of a catalog model.
	ModelId datadog.NullableString `json:"model_id,omitempty"`
	// Additional model names that a `custom_model` rule applies to. Set exactly one key:
	// `equals`, `starts_with`, `ends_with`, or `contains` with a non-empty string, or `or`
	// with a flat list of those conditions. Regular expressions, `and`, and nested `or`
	// are not supported. The compact JSON must be at most 1 KiB.
	// Only allowed on `custom_model` rules.
	ModelMatch NullableLLMObsCustomPricingModelMatch `json:"model_match,omitempty"`
	// Factor applied to the public rates. Required on multiplier rules, where it must be
	// greater than 0 and at most 50. Not allowed on other rule types.
	Multiplier datadog.NullableFloat64 `json:"multiplier,omitempty"`
	// Non-cached input rate, in USD per 1M tokens. Required on `custom_model` rules.
	NonCachedInputMtok datadog.NullableFloat64 `json:"non_cached_input_mtok,omitempty"`
	// Audio output rate, in USD per 1M tokens.
	OutputAudioMtok datadog.NullableFloat64 `json:"output_audio_mtok,omitempty"`
	// Image output rate, in USD per 1M tokens.
	OutputImageMtok datadog.NullableFloat64 `json:"output_image_mtok,omitempty"`
	// Output rate, in USD per 1M tokens. Required on `custom_model` rules.
	OutputMtok datadog.NullableFloat64 `json:"output_mtok,omitempty"`
	// The model provider ID, stored lowercase. Catalog rules must name a provider in the
	// public catalog.
	ProviderId string `json:"provider_id"`
	// How the rule prices spans.
	// `multiplier_for_model` scales the public rates of one catalog model.
	// `multiplier_for_provider` scales the public rates of every catalog model from a provider.
	// `custom_catalog_rates` overrides some or all public rates of a catalog model.
	// `custom_model` prices a model that is not in the public catalog.
	RuleType LLMObsCustomPricingRuleKind `json:"rule_type"`
	// The provider service tier the rule applies to. Only `standard` is supported.
	ServiceTier *LLMObsCustomPricingServiceTier `json:"service_tier,omitempty"`
	// Storage search rate, in USD per 1,000 calls.
	StorageSearchKcall datadog.NullableFloat64 `json:"storage_search_kcall,omitempty"`
	// Web search rate, in USD per 1,000 calls.
	WebSearchKcall datadog.NullableFloat64 `json:"web_search_kcall,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingRuleCreateAttributes instantiates a new LLMObsCustomPricingRuleCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingRuleCreateAttributes(providerId string, ruleType LLMObsCustomPricingRuleKind) *LLMObsCustomPricingRuleCreateAttributes {
	this := LLMObsCustomPricingRuleCreateAttributes{}
	this.ProviderId = providerId
	this.RuleType = ruleType
	var serviceTier LLMObsCustomPricingServiceTier = LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD
	this.ServiceTier = &serviceTier
	return &this
}

// NewLLMObsCustomPricingRuleCreateAttributesWithDefaults instantiates a new LLMObsCustomPricingRuleCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingRuleCreateAttributesWithDefaults() *LLMObsCustomPricingRuleCreateAttributes {
	this := LLMObsCustomPricingRuleCreateAttributes{}
	var serviceTier LLMObsCustomPricingServiceTier = LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD
	this.ServiceTier = &serviceTier
	return &this
}

// GetAppliesToTools returns the AppliesToTools field value if set, zero value otherwise.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetAppliesToTools() bool {
	if o == nil || o.AppliesToTools == nil {
		var ret bool
		return ret
	}
	return *o.AppliesToTools
}

// GetAppliesToToolsOk returns a tuple with the AppliesToTools field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetAppliesToToolsOk() (*bool, bool) {
	if o == nil || o.AppliesToTools == nil {
		return nil, false
	}
	return o.AppliesToTools, true
}

// HasAppliesToTools returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasAppliesToTools() bool {
	return o != nil && o.AppliesToTools != nil
}

// SetAppliesToTools gets a reference to the given bool and assigns it to the AppliesToTools field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetAppliesToTools(v bool) {
	o.AppliesToTools = &v
}

// GetCacheAudioReadMtok returns the CacheAudioReadMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheAudioReadMtok() float64 {
	if o == nil || o.CacheAudioReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheAudioReadMtok.Get()
}

// GetCacheAudioReadMtokOk returns a tuple with the CacheAudioReadMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheAudioReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheAudioReadMtok.Get(), o.CacheAudioReadMtok.IsSet()
}

// HasCacheAudioReadMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasCacheAudioReadMtok() bool {
	return o != nil && o.CacheAudioReadMtok.IsSet()
}

// SetCacheAudioReadMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheAudioReadMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheAudioReadMtok(v float64) {
	o.CacheAudioReadMtok.Set(&v)
}

// SetCacheAudioReadMtokNil sets the value for CacheAudioReadMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheAudioReadMtokNil() {
	o.CacheAudioReadMtok.Set(nil)
}

// UnsetCacheAudioReadMtok ensures that no value is present for CacheAudioReadMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetCacheAudioReadMtok() {
	o.CacheAudioReadMtok.Unset()
}

// GetCacheImageReadMtok returns the CacheImageReadMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheImageReadMtok() float64 {
	if o == nil || o.CacheImageReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheImageReadMtok.Get()
}

// GetCacheImageReadMtokOk returns a tuple with the CacheImageReadMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheImageReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheImageReadMtok.Get(), o.CacheImageReadMtok.IsSet()
}

// HasCacheImageReadMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasCacheImageReadMtok() bool {
	return o != nil && o.CacheImageReadMtok.IsSet()
}

// SetCacheImageReadMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheImageReadMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheImageReadMtok(v float64) {
	o.CacheImageReadMtok.Set(&v)
}

// SetCacheImageReadMtokNil sets the value for CacheImageReadMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheImageReadMtokNil() {
	o.CacheImageReadMtok.Set(nil)
}

// UnsetCacheImageReadMtok ensures that no value is present for CacheImageReadMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetCacheImageReadMtok() {
	o.CacheImageReadMtok.Unset()
}

// GetCacheReadInputMtok returns the CacheReadInputMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheReadInputMtok() float64 {
	if o == nil || o.CacheReadInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheReadInputMtok.Get()
}

// GetCacheReadInputMtokOk returns a tuple with the CacheReadInputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheReadInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheReadInputMtok.Get(), o.CacheReadInputMtok.IsSet()
}

// HasCacheReadInputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasCacheReadInputMtok() bool {
	return o != nil && o.CacheReadInputMtok.IsSet()
}

// SetCacheReadInputMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheReadInputMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheReadInputMtok(v float64) {
	o.CacheReadInputMtok.Set(&v)
}

// SetCacheReadInputMtokNil sets the value for CacheReadInputMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheReadInputMtokNil() {
	o.CacheReadInputMtok.Set(nil)
}

// UnsetCacheReadInputMtok ensures that no value is present for CacheReadInputMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetCacheReadInputMtok() {
	o.CacheReadInputMtok.Unset()
}

// GetCacheWriteMtok returns the CacheWriteMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheWriteMtok() float64 {
	if o == nil || o.CacheWriteMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheWriteMtok.Get()
}

// GetCacheWriteMtokOk returns a tuple with the CacheWriteMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetCacheWriteMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheWriteMtok.Get(), o.CacheWriteMtok.IsSet()
}

// HasCacheWriteMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasCacheWriteMtok() bool {
	return o != nil && o.CacheWriteMtok.IsSet()
}

// SetCacheWriteMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheWriteMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheWriteMtok(v float64) {
	o.CacheWriteMtok.Set(&v)
}

// SetCacheWriteMtokNil sets the value for CacheWriteMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetCacheWriteMtokNil() {
	o.CacheWriteMtok.Set(nil)
}

// UnsetCacheWriteMtok ensures that no value is present for CacheWriteMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetCacheWriteMtok() {
	o.CacheWriteMtok.Unset()
}

// GetExtraTiers returns the ExtraTiers field value if set, zero value otherwise.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetExtraTiers() []LLMObsCustomPricingTier {
	if o == nil || o.ExtraTiers == nil {
		var ret []LLMObsCustomPricingTier
		return ret
	}
	return o.ExtraTiers
}

// GetExtraTiersOk returns a tuple with the ExtraTiers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetExtraTiersOk() (*[]LLMObsCustomPricingTier, bool) {
	if o == nil || o.ExtraTiers == nil {
		return nil, false
	}
	return &o.ExtraTiers, true
}

// HasExtraTiers returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasExtraTiers() bool {
	return o != nil && o.ExtraTiers != nil
}

// SetExtraTiers gets a reference to the given []LLMObsCustomPricingTier and assigns it to the ExtraTiers field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetExtraTiers(v []LLMObsCustomPricingTier) {
	o.ExtraTiers = v
}

// GetInputAudioMtok returns the InputAudioMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetInputAudioMtok() float64 {
	if o == nil || o.InputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputAudioMtok.Get()
}

// GetInputAudioMtokOk returns a tuple with the InputAudioMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetInputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputAudioMtok.Get(), o.InputAudioMtok.IsSet()
}

// HasInputAudioMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasInputAudioMtok() bool {
	return o != nil && o.InputAudioMtok.IsSet()
}

// SetInputAudioMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the InputAudioMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetInputAudioMtok(v float64) {
	o.InputAudioMtok.Set(&v)
}

// SetInputAudioMtokNil sets the value for InputAudioMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetInputAudioMtokNil() {
	o.InputAudioMtok.Set(nil)
}

// UnsetInputAudioMtok ensures that no value is present for InputAudioMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetInputAudioMtok() {
	o.InputAudioMtok.Unset()
}

// GetInputImageMtok returns the InputImageMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetInputImageMtok() float64 {
	if o == nil || o.InputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputImageMtok.Get()
}

// GetInputImageMtokOk returns a tuple with the InputImageMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetInputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputImageMtok.Get(), o.InputImageMtok.IsSet()
}

// HasInputImageMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasInputImageMtok() bool {
	return o != nil && o.InputImageMtok.IsSet()
}

// SetInputImageMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the InputImageMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetInputImageMtok(v float64) {
	o.InputImageMtok.Set(&v)
}

// SetInputImageMtokNil sets the value for InputImageMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetInputImageMtokNil() {
	o.InputImageMtok.Set(nil)
}

// UnsetInputImageMtok ensures that no value is present for InputImageMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetInputImageMtok() {
	o.InputImageMtok.Unset()
}

// GetModelId returns the ModelId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetModelId() string {
	if o == nil || o.ModelId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ModelId.Get()
}

// GetModelIdOk returns a tuple with the ModelId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetModelIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelId.Get(), o.ModelId.IsSet()
}

// HasModelId returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasModelId() bool {
	return o != nil && o.ModelId.IsSet()
}

// SetModelId gets a reference to the given datadog.NullableString and assigns it to the ModelId field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetModelId(v string) {
	o.ModelId.Set(&v)
}

// SetModelIdNil sets the value for ModelId to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetModelIdNil() {
	o.ModelId.Set(nil)
}

// UnsetModelId ensures that no value is present for ModelId, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetModelId() {
	o.ModelId.Unset()
}

// GetModelMatch returns the ModelMatch field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetModelMatch() LLMObsCustomPricingModelMatch {
	if o == nil || o.ModelMatch.Get() == nil {
		var ret LLMObsCustomPricingModelMatch
		return ret
	}
	return *o.ModelMatch.Get()
}

// GetModelMatchOk returns a tuple with the ModelMatch field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetModelMatchOk() (*LLMObsCustomPricingModelMatch, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelMatch.Get(), o.ModelMatch.IsSet()
}

// HasModelMatch returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasModelMatch() bool {
	return o != nil && o.ModelMatch.IsSet()
}

// SetModelMatch gets a reference to the given NullableLLMObsCustomPricingModelMatch and assigns it to the ModelMatch field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetModelMatch(v LLMObsCustomPricingModelMatch) {
	o.ModelMatch.Set(&v)
}

// SetModelMatchNil sets the value for ModelMatch to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetModelMatchNil() {
	o.ModelMatch.Set(nil)
}

// UnsetModelMatch ensures that no value is present for ModelMatch, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetModelMatch() {
	o.ModelMatch.Unset()
}

// GetMultiplier returns the Multiplier field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetMultiplier() float64 {
	if o == nil || o.Multiplier.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Multiplier.Get()
}

// GetMultiplierOk returns a tuple with the Multiplier field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetMultiplierOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Multiplier.Get(), o.Multiplier.IsSet()
}

// HasMultiplier returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasMultiplier() bool {
	return o != nil && o.Multiplier.IsSet()
}

// SetMultiplier gets a reference to the given datadog.NullableFloat64 and assigns it to the Multiplier field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetMultiplier(v float64) {
	o.Multiplier.Set(&v)
}

// SetMultiplierNil sets the value for Multiplier to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetMultiplierNil() {
	o.Multiplier.Set(nil)
}

// UnsetMultiplier ensures that no value is present for Multiplier, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetMultiplier() {
	o.Multiplier.Unset()
}

// GetNonCachedInputMtok returns the NonCachedInputMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetNonCachedInputMtok() float64 {
	if o == nil || o.NonCachedInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.NonCachedInputMtok.Get()
}

// GetNonCachedInputMtokOk returns a tuple with the NonCachedInputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetNonCachedInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.NonCachedInputMtok.Get(), o.NonCachedInputMtok.IsSet()
}

// HasNonCachedInputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasNonCachedInputMtok() bool {
	return o != nil && o.NonCachedInputMtok.IsSet()
}

// SetNonCachedInputMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the NonCachedInputMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetNonCachedInputMtok(v float64) {
	o.NonCachedInputMtok.Set(&v)
}

// SetNonCachedInputMtokNil sets the value for NonCachedInputMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetNonCachedInputMtokNil() {
	o.NonCachedInputMtok.Set(nil)
}

// UnsetNonCachedInputMtok ensures that no value is present for NonCachedInputMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetNonCachedInputMtok() {
	o.NonCachedInputMtok.Unset()
}

// GetOutputAudioMtok returns the OutputAudioMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetOutputAudioMtok() float64 {
	if o == nil || o.OutputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputAudioMtok.Get()
}

// GetOutputAudioMtokOk returns a tuple with the OutputAudioMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetOutputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputAudioMtok.Get(), o.OutputAudioMtok.IsSet()
}

// HasOutputAudioMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasOutputAudioMtok() bool {
	return o != nil && o.OutputAudioMtok.IsSet()
}

// SetOutputAudioMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the OutputAudioMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetOutputAudioMtok(v float64) {
	o.OutputAudioMtok.Set(&v)
}

// SetOutputAudioMtokNil sets the value for OutputAudioMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetOutputAudioMtokNil() {
	o.OutputAudioMtok.Set(nil)
}

// UnsetOutputAudioMtok ensures that no value is present for OutputAudioMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetOutputAudioMtok() {
	o.OutputAudioMtok.Unset()
}

// GetOutputImageMtok returns the OutputImageMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetOutputImageMtok() float64 {
	if o == nil || o.OutputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputImageMtok.Get()
}

// GetOutputImageMtokOk returns a tuple with the OutputImageMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetOutputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputImageMtok.Get(), o.OutputImageMtok.IsSet()
}

// HasOutputImageMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasOutputImageMtok() bool {
	return o != nil && o.OutputImageMtok.IsSet()
}

// SetOutputImageMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the OutputImageMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetOutputImageMtok(v float64) {
	o.OutputImageMtok.Set(&v)
}

// SetOutputImageMtokNil sets the value for OutputImageMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetOutputImageMtokNil() {
	o.OutputImageMtok.Set(nil)
}

// UnsetOutputImageMtok ensures that no value is present for OutputImageMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetOutputImageMtok() {
	o.OutputImageMtok.Unset()
}

// GetOutputMtok returns the OutputMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetOutputMtok() float64 {
	if o == nil || o.OutputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputMtok.Get()
}

// GetOutputMtokOk returns a tuple with the OutputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetOutputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputMtok.Get(), o.OutputMtok.IsSet()
}

// HasOutputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasOutputMtok() bool {
	return o != nil && o.OutputMtok.IsSet()
}

// SetOutputMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the OutputMtok field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetOutputMtok(v float64) {
	o.OutputMtok.Set(&v)
}

// SetOutputMtokNil sets the value for OutputMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetOutputMtokNil() {
	o.OutputMtok.Set(nil)
}

// UnsetOutputMtok ensures that no value is present for OutputMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetOutputMtok() {
	o.OutputMtok.Unset()
}

// GetProviderId returns the ProviderId field value.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetProviderId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetProviderIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderId, true
}

// SetProviderId sets field value.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetProviderId(v string) {
	o.ProviderId = v
}

// GetRuleType returns the RuleType field value.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetRuleType() LLMObsCustomPricingRuleKind {
	if o == nil {
		var ret LLMObsCustomPricingRuleKind
		return ret
	}
	return o.RuleType
}

// GetRuleTypeOk returns a tuple with the RuleType field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetRuleTypeOk() (*LLMObsCustomPricingRuleKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleType, true
}

// SetRuleType sets field value.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetRuleType(v LLMObsCustomPricingRuleKind) {
	o.RuleType = v
}

// GetServiceTier returns the ServiceTier field value if set, zero value otherwise.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetServiceTier() LLMObsCustomPricingServiceTier {
	if o == nil || o.ServiceTier == nil {
		var ret LLMObsCustomPricingServiceTier
		return ret
	}
	return *o.ServiceTier
}

// GetServiceTierOk returns a tuple with the ServiceTier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetServiceTierOk() (*LLMObsCustomPricingServiceTier, bool) {
	if o == nil || o.ServiceTier == nil {
		return nil, false
	}
	return o.ServiceTier, true
}

// HasServiceTier returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasServiceTier() bool {
	return o != nil && o.ServiceTier != nil
}

// SetServiceTier gets a reference to the given LLMObsCustomPricingServiceTier and assigns it to the ServiceTier field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetServiceTier(v LLMObsCustomPricingServiceTier) {
	o.ServiceTier = &v
}

// GetStorageSearchKcall returns the StorageSearchKcall field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetStorageSearchKcall() float64 {
	if o == nil || o.StorageSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.StorageSearchKcall.Get()
}

// GetStorageSearchKcallOk returns a tuple with the StorageSearchKcall field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetStorageSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.StorageSearchKcall.Get(), o.StorageSearchKcall.IsSet()
}

// HasStorageSearchKcall returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasStorageSearchKcall() bool {
	return o != nil && o.StorageSearchKcall.IsSet()
}

// SetStorageSearchKcall gets a reference to the given datadog.NullableFloat64 and assigns it to the StorageSearchKcall field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetStorageSearchKcall(v float64) {
	o.StorageSearchKcall.Set(&v)
}

// SetStorageSearchKcallNil sets the value for StorageSearchKcall to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetStorageSearchKcallNil() {
	o.StorageSearchKcall.Set(nil)
}

// UnsetStorageSearchKcall ensures that no value is present for StorageSearchKcall, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetStorageSearchKcall() {
	o.StorageSearchKcall.Unset()
}

// GetWebSearchKcall returns the WebSearchKcall field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleCreateAttributes) GetWebSearchKcall() float64 {
	if o == nil || o.WebSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.WebSearchKcall.Get()
}

// GetWebSearchKcallOk returns a tuple with the WebSearchKcall field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleCreateAttributes) GetWebSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.WebSearchKcall.Get(), o.WebSearchKcall.IsSet()
}

// HasWebSearchKcall returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleCreateAttributes) HasWebSearchKcall() bool {
	return o != nil && o.WebSearchKcall.IsSet()
}

// SetWebSearchKcall gets a reference to the given datadog.NullableFloat64 and assigns it to the WebSearchKcall field.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetWebSearchKcall(v float64) {
	o.WebSearchKcall.Set(&v)
}

// SetWebSearchKcallNil sets the value for WebSearchKcall to be an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) SetWebSearchKcallNil() {
	o.WebSearchKcall.Set(nil)
}

// UnsetWebSearchKcall ensures that no value is present for WebSearchKcall, not even an explicit nil.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnsetWebSearchKcall() {
	o.WebSearchKcall.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingRuleCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AppliesToTools != nil {
		toSerialize["applies_to_tools"] = o.AppliesToTools
	}
	if o.CacheAudioReadMtok.IsSet() {
		toSerialize["cache_audio_read_mtok"] = o.CacheAudioReadMtok.Get()
	}
	if o.CacheImageReadMtok.IsSet() {
		toSerialize["cache_image_read_mtok"] = o.CacheImageReadMtok.Get()
	}
	if o.CacheReadInputMtok.IsSet() {
		toSerialize["cache_read_input_mtok"] = o.CacheReadInputMtok.Get()
	}
	if o.CacheWriteMtok.IsSet() {
		toSerialize["cache_write_mtok"] = o.CacheWriteMtok.Get()
	}
	if o.ExtraTiers != nil {
		toSerialize["extra_tiers"] = o.ExtraTiers
	}
	if o.InputAudioMtok.IsSet() {
		toSerialize["input_audio_mtok"] = o.InputAudioMtok.Get()
	}
	if o.InputImageMtok.IsSet() {
		toSerialize["input_image_mtok"] = o.InputImageMtok.Get()
	}
	if o.ModelId.IsSet() {
		toSerialize["model_id"] = o.ModelId.Get()
	}
	if o.ModelMatch.IsSet() {
		toSerialize["model_match"] = o.ModelMatch.Get()
	}
	if o.Multiplier.IsSet() {
		toSerialize["multiplier"] = o.Multiplier.Get()
	}
	if o.NonCachedInputMtok.IsSet() {
		toSerialize["non_cached_input_mtok"] = o.NonCachedInputMtok.Get()
	}
	if o.OutputAudioMtok.IsSet() {
		toSerialize["output_audio_mtok"] = o.OutputAudioMtok.Get()
	}
	if o.OutputImageMtok.IsSet() {
		toSerialize["output_image_mtok"] = o.OutputImageMtok.Get()
	}
	if o.OutputMtok.IsSet() {
		toSerialize["output_mtok"] = o.OutputMtok.Get()
	}
	toSerialize["provider_id"] = o.ProviderId
	toSerialize["rule_type"] = o.RuleType
	if o.ServiceTier != nil {
		toSerialize["service_tier"] = o.ServiceTier
	}
	if o.StorageSearchKcall.IsSet() {
		toSerialize["storage_search_kcall"] = o.StorageSearchKcall.Get()
	}
	if o.WebSearchKcall.IsSet() {
		toSerialize["web_search_kcall"] = o.WebSearchKcall.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingRuleCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AppliesToTools     *bool                                 `json:"applies_to_tools,omitempty"`
		CacheAudioReadMtok datadog.NullableFloat64               `json:"cache_audio_read_mtok,omitempty"`
		CacheImageReadMtok datadog.NullableFloat64               `json:"cache_image_read_mtok,omitempty"`
		CacheReadInputMtok datadog.NullableFloat64               `json:"cache_read_input_mtok,omitempty"`
		CacheWriteMtok     datadog.NullableFloat64               `json:"cache_write_mtok,omitempty"`
		ExtraTiers         []LLMObsCustomPricingTier             `json:"extra_tiers,omitempty"`
		InputAudioMtok     datadog.NullableFloat64               `json:"input_audio_mtok,omitempty"`
		InputImageMtok     datadog.NullableFloat64               `json:"input_image_mtok,omitempty"`
		ModelId            datadog.NullableString                `json:"model_id,omitempty"`
		ModelMatch         NullableLLMObsCustomPricingModelMatch `json:"model_match,omitempty"`
		Multiplier         datadog.NullableFloat64               `json:"multiplier,omitempty"`
		NonCachedInputMtok datadog.NullableFloat64               `json:"non_cached_input_mtok,omitempty"`
		OutputAudioMtok    datadog.NullableFloat64               `json:"output_audio_mtok,omitempty"`
		OutputImageMtok    datadog.NullableFloat64               `json:"output_image_mtok,omitempty"`
		OutputMtok         datadog.NullableFloat64               `json:"output_mtok,omitempty"`
		ProviderId         *string                               `json:"provider_id"`
		RuleType           *LLMObsCustomPricingRuleKind          `json:"rule_type"`
		ServiceTier        *LLMObsCustomPricingServiceTier       `json:"service_tier,omitempty"`
		StorageSearchKcall datadog.NullableFloat64               `json:"storage_search_kcall,omitempty"`
		WebSearchKcall     datadog.NullableFloat64               `json:"web_search_kcall,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ProviderId == nil {
		return fmt.Errorf("required field provider_id missing")
	}
	if all.RuleType == nil {
		return fmt.Errorf("required field rule_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"applies_to_tools", "cache_audio_read_mtok", "cache_image_read_mtok", "cache_read_input_mtok", "cache_write_mtok", "extra_tiers", "input_audio_mtok", "input_image_mtok", "model_id", "model_match", "multiplier", "non_cached_input_mtok", "output_audio_mtok", "output_image_mtok", "output_mtok", "provider_id", "rule_type", "service_tier", "storage_search_kcall", "web_search_kcall"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AppliesToTools = all.AppliesToTools
	o.CacheAudioReadMtok = all.CacheAudioReadMtok
	o.CacheImageReadMtok = all.CacheImageReadMtok
	o.CacheReadInputMtok = all.CacheReadInputMtok
	o.CacheWriteMtok = all.CacheWriteMtok
	o.ExtraTiers = all.ExtraTiers
	o.InputAudioMtok = all.InputAudioMtok
	o.InputImageMtok = all.InputImageMtok
	o.ModelId = all.ModelId
	o.ModelMatch = all.ModelMatch
	o.Multiplier = all.Multiplier
	o.NonCachedInputMtok = all.NonCachedInputMtok
	o.OutputAudioMtok = all.OutputAudioMtok
	o.OutputImageMtok = all.OutputImageMtok
	o.OutputMtok = all.OutputMtok
	o.ProviderId = *all.ProviderId
	if !all.RuleType.IsValid() {
		hasInvalidField = true
	} else {
		o.RuleType = *all.RuleType
	}
	if all.ServiceTier != nil && !all.ServiceTier.IsValid() {
		hasInvalidField = true
	} else {
		o.ServiceTier = all.ServiceTier
	}
	o.StorageSearchKcall = all.StorageSearchKcall
	o.WebSearchKcall = all.WebSearchKcall

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
