// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingRuleUpdateAttributes Fields to change on a custom pricing rule, applied as a JSON merge patch: a field left out
// keeps its value, and `null` clears it. `rule_type`, `provider_id`, `model_id`, and
// `service_tier` can't change; if sent, they must match the stored rule. A provider-wide rule
// has no `model_id`, so only an omitted `model_id` or `null` matches it.
type LLMObsCustomPricingRuleUpdateAttributes struct {
	// Whether the multiplier also applies to tool call rates. `null` sets it to `false`.
	AppliesToTools datadog.NullableBool `json:"applies_to_tools,omitempty"`
	// Cached audio input rate, in USD per 1M tokens.
	CacheAudioReadMtok datadog.NullableFloat64 `json:"cache_audio_read_mtok,omitempty"`
	// Cached image input rate, in USD per 1M tokens.
	CacheImageReadMtok datadog.NullableFloat64 `json:"cache_image_read_mtok,omitempty"`
	// Cache-read input rate, in USD per 1M tokens.
	CacheReadInputMtok datadog.NullableFloat64 `json:"cache_read_input_mtok,omitempty"`
	// Cache-write input rate, in USD per 1M tokens.
	CacheWriteMtok datadog.NullableFloat64 `json:"cache_write_mtok,omitempty"`
	// Long-context tiers, in strictly increasing `min_input_tokens` order. At most 10 tiers.
	// Replaces the rule's tiers; `null` removes them.
	// Only allowed on `custom_catalog_rates` and `custom_model` rules.
	ExtraTiers []LLMObsCustomPricingTier `json:"extra_tiers,omitempty"`
	// Audio input rate, in USD per 1M tokens.
	InputAudioMtok datadog.NullableFloat64 `json:"input_audio_mtok,omitempty"`
	// Image input rate, in USD per 1M tokens.
	InputImageMtok datadog.NullableFloat64 `json:"input_image_mtok,omitempty"`
	// The rule's model ID. Can't change.
	ModelId datadog.NullableString `json:"model_id,omitempty"`
	// Additional model names that a `custom_model` rule applies to. Set exactly one key:
	// `equals`, `starts_with`, `ends_with`, or `contains` with a non-empty string, or `or`
	// with a flat list of those conditions. Regular expressions, `and`, and nested `or`
	// are not supported. The compact JSON must be at most 1 KiB.
	// Only allowed on `custom_model` rules.
	ModelMatch NullableLLMObsCustomPricingModelMatch `json:"model_match,omitempty"`
	// Factor applied to the public rates, greater than 0 and at most 50.
	Multiplier datadog.NullableFloat64 `json:"multiplier,omitempty"`
	// Non-cached input rate, in USD per 1M tokens.
	NonCachedInputMtok datadog.NullableFloat64 `json:"non_cached_input_mtok,omitempty"`
	// Audio output rate, in USD per 1M tokens.
	OutputAudioMtok datadog.NullableFloat64 `json:"output_audio_mtok,omitempty"`
	// Image output rate, in USD per 1M tokens.
	OutputImageMtok datadog.NullableFloat64 `json:"output_image_mtok,omitempty"`
	// Output rate, in USD per 1M tokens.
	OutputMtok datadog.NullableFloat64 `json:"output_mtok,omitempty"`
	// The rule's provider ID. Can't change.
	ProviderId datadog.NullableString `json:"provider_id,omitempty"`
	// How the rule prices spans.
	// `multiplier_for_model` scales the public rates of one catalog model.
	// `multiplier_for_provider` scales the public rates of every catalog model from a provider.
	// `custom_catalog_rates` overrides some or all public rates of a catalog model.
	// `custom_model` prices a model that is not in the public catalog.
	RuleType *LLMObsCustomPricingRuleKind `json:"rule_type,omitempty"`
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

// NewLLMObsCustomPricingRuleUpdateAttributes instantiates a new LLMObsCustomPricingRuleUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingRuleUpdateAttributes() *LLMObsCustomPricingRuleUpdateAttributes {
	this := LLMObsCustomPricingRuleUpdateAttributes{}
	var serviceTier LLMObsCustomPricingServiceTier = LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD
	this.ServiceTier = &serviceTier
	return &this
}

// NewLLMObsCustomPricingRuleUpdateAttributesWithDefaults instantiates a new LLMObsCustomPricingRuleUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingRuleUpdateAttributesWithDefaults() *LLMObsCustomPricingRuleUpdateAttributes {
	this := LLMObsCustomPricingRuleUpdateAttributes{}
	var serviceTier LLMObsCustomPricingServiceTier = LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD
	this.ServiceTier = &serviceTier
	return &this
}

// GetAppliesToTools returns the AppliesToTools field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetAppliesToTools() bool {
	if o == nil || o.AppliesToTools.Get() == nil {
		var ret bool
		return ret
	}
	return *o.AppliesToTools.Get()
}

// GetAppliesToToolsOk returns a tuple with the AppliesToTools field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetAppliesToToolsOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.AppliesToTools.Get(), o.AppliesToTools.IsSet()
}

// HasAppliesToTools returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasAppliesToTools() bool {
	return o != nil && o.AppliesToTools.IsSet()
}

// SetAppliesToTools gets a reference to the given datadog.NullableBool and assigns it to the AppliesToTools field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetAppliesToTools(v bool) {
	o.AppliesToTools.Set(&v)
}

// SetAppliesToToolsNil sets the value for AppliesToTools to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetAppliesToToolsNil() {
	o.AppliesToTools.Set(nil)
}

// UnsetAppliesToTools ensures that no value is present for AppliesToTools, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetAppliesToTools() {
	o.AppliesToTools.Unset()
}

// GetCacheAudioReadMtok returns the CacheAudioReadMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheAudioReadMtok() float64 {
	if o == nil || o.CacheAudioReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheAudioReadMtok.Get()
}

// GetCacheAudioReadMtokOk returns a tuple with the CacheAudioReadMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheAudioReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheAudioReadMtok.Get(), o.CacheAudioReadMtok.IsSet()
}

// HasCacheAudioReadMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasCacheAudioReadMtok() bool {
	return o != nil && o.CacheAudioReadMtok.IsSet()
}

// SetCacheAudioReadMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheAudioReadMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheAudioReadMtok(v float64) {
	o.CacheAudioReadMtok.Set(&v)
}

// SetCacheAudioReadMtokNil sets the value for CacheAudioReadMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheAudioReadMtokNil() {
	o.CacheAudioReadMtok.Set(nil)
}

// UnsetCacheAudioReadMtok ensures that no value is present for CacheAudioReadMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetCacheAudioReadMtok() {
	o.CacheAudioReadMtok.Unset()
}

// GetCacheImageReadMtok returns the CacheImageReadMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheImageReadMtok() float64 {
	if o == nil || o.CacheImageReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheImageReadMtok.Get()
}

// GetCacheImageReadMtokOk returns a tuple with the CacheImageReadMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheImageReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheImageReadMtok.Get(), o.CacheImageReadMtok.IsSet()
}

// HasCacheImageReadMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasCacheImageReadMtok() bool {
	return o != nil && o.CacheImageReadMtok.IsSet()
}

// SetCacheImageReadMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheImageReadMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheImageReadMtok(v float64) {
	o.CacheImageReadMtok.Set(&v)
}

// SetCacheImageReadMtokNil sets the value for CacheImageReadMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheImageReadMtokNil() {
	o.CacheImageReadMtok.Set(nil)
}

// UnsetCacheImageReadMtok ensures that no value is present for CacheImageReadMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetCacheImageReadMtok() {
	o.CacheImageReadMtok.Unset()
}

// GetCacheReadInputMtok returns the CacheReadInputMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheReadInputMtok() float64 {
	if o == nil || o.CacheReadInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheReadInputMtok.Get()
}

// GetCacheReadInputMtokOk returns a tuple with the CacheReadInputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheReadInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheReadInputMtok.Get(), o.CacheReadInputMtok.IsSet()
}

// HasCacheReadInputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasCacheReadInputMtok() bool {
	return o != nil && o.CacheReadInputMtok.IsSet()
}

// SetCacheReadInputMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheReadInputMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheReadInputMtok(v float64) {
	o.CacheReadInputMtok.Set(&v)
}

// SetCacheReadInputMtokNil sets the value for CacheReadInputMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheReadInputMtokNil() {
	o.CacheReadInputMtok.Set(nil)
}

// UnsetCacheReadInputMtok ensures that no value is present for CacheReadInputMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetCacheReadInputMtok() {
	o.CacheReadInputMtok.Unset()
}

// GetCacheWriteMtok returns the CacheWriteMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheWriteMtok() float64 {
	if o == nil || o.CacheWriteMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheWriteMtok.Get()
}

// GetCacheWriteMtokOk returns a tuple with the CacheWriteMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetCacheWriteMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheWriteMtok.Get(), o.CacheWriteMtok.IsSet()
}

// HasCacheWriteMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasCacheWriteMtok() bool {
	return o != nil && o.CacheWriteMtok.IsSet()
}

// SetCacheWriteMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the CacheWriteMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheWriteMtok(v float64) {
	o.CacheWriteMtok.Set(&v)
}

// SetCacheWriteMtokNil sets the value for CacheWriteMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetCacheWriteMtokNil() {
	o.CacheWriteMtok.Set(nil)
}

// UnsetCacheWriteMtok ensures that no value is present for CacheWriteMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetCacheWriteMtok() {
	o.CacheWriteMtok.Unset()
}

// GetExtraTiers returns the ExtraTiers field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetExtraTiers() []LLMObsCustomPricingTier {
	if o == nil {
		var ret []LLMObsCustomPricingTier
		return ret
	}
	return o.ExtraTiers
}

// GetExtraTiersOk returns a tuple with the ExtraTiers field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetExtraTiersOk() (*[]LLMObsCustomPricingTier, bool) {
	if o == nil || o.ExtraTiers == nil {
		return nil, false
	}
	return &o.ExtraTiers, true
}

// HasExtraTiers returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasExtraTiers() bool {
	return o != nil && o.ExtraTiers != nil
}

// SetExtraTiers gets a reference to the given []LLMObsCustomPricingTier and assigns it to the ExtraTiers field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetExtraTiers(v []LLMObsCustomPricingTier) {
	o.ExtraTiers = v
}

// GetInputAudioMtok returns the InputAudioMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetInputAudioMtok() float64 {
	if o == nil || o.InputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputAudioMtok.Get()
}

// GetInputAudioMtokOk returns a tuple with the InputAudioMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetInputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputAudioMtok.Get(), o.InputAudioMtok.IsSet()
}

// HasInputAudioMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasInputAudioMtok() bool {
	return o != nil && o.InputAudioMtok.IsSet()
}

// SetInputAudioMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the InputAudioMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetInputAudioMtok(v float64) {
	o.InputAudioMtok.Set(&v)
}

// SetInputAudioMtokNil sets the value for InputAudioMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetInputAudioMtokNil() {
	o.InputAudioMtok.Set(nil)
}

// UnsetInputAudioMtok ensures that no value is present for InputAudioMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetInputAudioMtok() {
	o.InputAudioMtok.Unset()
}

// GetInputImageMtok returns the InputImageMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetInputImageMtok() float64 {
	if o == nil || o.InputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputImageMtok.Get()
}

// GetInputImageMtokOk returns a tuple with the InputImageMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetInputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputImageMtok.Get(), o.InputImageMtok.IsSet()
}

// HasInputImageMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasInputImageMtok() bool {
	return o != nil && o.InputImageMtok.IsSet()
}

// SetInputImageMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the InputImageMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetInputImageMtok(v float64) {
	o.InputImageMtok.Set(&v)
}

// SetInputImageMtokNil sets the value for InputImageMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetInputImageMtokNil() {
	o.InputImageMtok.Set(nil)
}

// UnsetInputImageMtok ensures that no value is present for InputImageMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetInputImageMtok() {
	o.InputImageMtok.Unset()
}

// GetModelId returns the ModelId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetModelId() string {
	if o == nil || o.ModelId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ModelId.Get()
}

// GetModelIdOk returns a tuple with the ModelId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetModelIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelId.Get(), o.ModelId.IsSet()
}

// HasModelId returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasModelId() bool {
	return o != nil && o.ModelId.IsSet()
}

// SetModelId gets a reference to the given datadog.NullableString and assigns it to the ModelId field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetModelId(v string) {
	o.ModelId.Set(&v)
}

// SetModelIdNil sets the value for ModelId to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetModelIdNil() {
	o.ModelId.Set(nil)
}

// UnsetModelId ensures that no value is present for ModelId, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetModelId() {
	o.ModelId.Unset()
}

// GetModelMatch returns the ModelMatch field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetModelMatch() LLMObsCustomPricingModelMatch {
	if o == nil || o.ModelMatch.Get() == nil {
		var ret LLMObsCustomPricingModelMatch
		return ret
	}
	return *o.ModelMatch.Get()
}

// GetModelMatchOk returns a tuple with the ModelMatch field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetModelMatchOk() (*LLMObsCustomPricingModelMatch, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelMatch.Get(), o.ModelMatch.IsSet()
}

// HasModelMatch returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasModelMatch() bool {
	return o != nil && o.ModelMatch.IsSet()
}

// SetModelMatch gets a reference to the given NullableLLMObsCustomPricingModelMatch and assigns it to the ModelMatch field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetModelMatch(v LLMObsCustomPricingModelMatch) {
	o.ModelMatch.Set(&v)
}

// SetModelMatchNil sets the value for ModelMatch to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetModelMatchNil() {
	o.ModelMatch.Set(nil)
}

// UnsetModelMatch ensures that no value is present for ModelMatch, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetModelMatch() {
	o.ModelMatch.Unset()
}

// GetMultiplier returns the Multiplier field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetMultiplier() float64 {
	if o == nil || o.Multiplier.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Multiplier.Get()
}

// GetMultiplierOk returns a tuple with the Multiplier field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetMultiplierOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Multiplier.Get(), o.Multiplier.IsSet()
}

// HasMultiplier returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasMultiplier() bool {
	return o != nil && o.Multiplier.IsSet()
}

// SetMultiplier gets a reference to the given datadog.NullableFloat64 and assigns it to the Multiplier field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetMultiplier(v float64) {
	o.Multiplier.Set(&v)
}

// SetMultiplierNil sets the value for Multiplier to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetMultiplierNil() {
	o.Multiplier.Set(nil)
}

// UnsetMultiplier ensures that no value is present for Multiplier, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetMultiplier() {
	o.Multiplier.Unset()
}

// GetNonCachedInputMtok returns the NonCachedInputMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetNonCachedInputMtok() float64 {
	if o == nil || o.NonCachedInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.NonCachedInputMtok.Get()
}

// GetNonCachedInputMtokOk returns a tuple with the NonCachedInputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetNonCachedInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.NonCachedInputMtok.Get(), o.NonCachedInputMtok.IsSet()
}

// HasNonCachedInputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasNonCachedInputMtok() bool {
	return o != nil && o.NonCachedInputMtok.IsSet()
}

// SetNonCachedInputMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the NonCachedInputMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetNonCachedInputMtok(v float64) {
	o.NonCachedInputMtok.Set(&v)
}

// SetNonCachedInputMtokNil sets the value for NonCachedInputMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetNonCachedInputMtokNil() {
	o.NonCachedInputMtok.Set(nil)
}

// UnsetNonCachedInputMtok ensures that no value is present for NonCachedInputMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetNonCachedInputMtok() {
	o.NonCachedInputMtok.Unset()
}

// GetOutputAudioMtok returns the OutputAudioMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetOutputAudioMtok() float64 {
	if o == nil || o.OutputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputAudioMtok.Get()
}

// GetOutputAudioMtokOk returns a tuple with the OutputAudioMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetOutputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputAudioMtok.Get(), o.OutputAudioMtok.IsSet()
}

// HasOutputAudioMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasOutputAudioMtok() bool {
	return o != nil && o.OutputAudioMtok.IsSet()
}

// SetOutputAudioMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the OutputAudioMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetOutputAudioMtok(v float64) {
	o.OutputAudioMtok.Set(&v)
}

// SetOutputAudioMtokNil sets the value for OutputAudioMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetOutputAudioMtokNil() {
	o.OutputAudioMtok.Set(nil)
}

// UnsetOutputAudioMtok ensures that no value is present for OutputAudioMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetOutputAudioMtok() {
	o.OutputAudioMtok.Unset()
}

// GetOutputImageMtok returns the OutputImageMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetOutputImageMtok() float64 {
	if o == nil || o.OutputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputImageMtok.Get()
}

// GetOutputImageMtokOk returns a tuple with the OutputImageMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetOutputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputImageMtok.Get(), o.OutputImageMtok.IsSet()
}

// HasOutputImageMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasOutputImageMtok() bool {
	return o != nil && o.OutputImageMtok.IsSet()
}

// SetOutputImageMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the OutputImageMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetOutputImageMtok(v float64) {
	o.OutputImageMtok.Set(&v)
}

// SetOutputImageMtokNil sets the value for OutputImageMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetOutputImageMtokNil() {
	o.OutputImageMtok.Set(nil)
}

// UnsetOutputImageMtok ensures that no value is present for OutputImageMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetOutputImageMtok() {
	o.OutputImageMtok.Unset()
}

// GetOutputMtok returns the OutputMtok field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetOutputMtok() float64 {
	if o == nil || o.OutputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputMtok.Get()
}

// GetOutputMtokOk returns a tuple with the OutputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetOutputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputMtok.Get(), o.OutputMtok.IsSet()
}

// HasOutputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasOutputMtok() bool {
	return o != nil && o.OutputMtok.IsSet()
}

// SetOutputMtok gets a reference to the given datadog.NullableFloat64 and assigns it to the OutputMtok field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetOutputMtok(v float64) {
	o.OutputMtok.Set(&v)
}

// SetOutputMtokNil sets the value for OutputMtok to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetOutputMtokNil() {
	o.OutputMtok.Set(nil)
}

// UnsetOutputMtok ensures that no value is present for OutputMtok, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetOutputMtok() {
	o.OutputMtok.Unset()
}

// GetProviderId returns the ProviderId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetProviderId() string {
	if o == nil || o.ProviderId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ProviderId.Get()
}

// GetProviderIdOk returns a tuple with the ProviderId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetProviderIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ProviderId.Get(), o.ProviderId.IsSet()
}

// HasProviderId returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasProviderId() bool {
	return o != nil && o.ProviderId.IsSet()
}

// SetProviderId gets a reference to the given datadog.NullableString and assigns it to the ProviderId field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetProviderId(v string) {
	o.ProviderId.Set(&v)
}

// SetProviderIdNil sets the value for ProviderId to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetProviderIdNil() {
	o.ProviderId.Set(nil)
}

// UnsetProviderId ensures that no value is present for ProviderId, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetProviderId() {
	o.ProviderId.Unset()
}

// GetRuleType returns the RuleType field value if set, zero value otherwise.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetRuleType() LLMObsCustomPricingRuleKind {
	if o == nil || o.RuleType == nil {
		var ret LLMObsCustomPricingRuleKind
		return ret
	}
	return *o.RuleType
}

// GetRuleTypeOk returns a tuple with the RuleType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetRuleTypeOk() (*LLMObsCustomPricingRuleKind, bool) {
	if o == nil || o.RuleType == nil {
		return nil, false
	}
	return o.RuleType, true
}

// HasRuleType returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasRuleType() bool {
	return o != nil && o.RuleType != nil
}

// SetRuleType gets a reference to the given LLMObsCustomPricingRuleKind and assigns it to the RuleType field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetRuleType(v LLMObsCustomPricingRuleKind) {
	o.RuleType = &v
}

// GetServiceTier returns the ServiceTier field value if set, zero value otherwise.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetServiceTier() LLMObsCustomPricingServiceTier {
	if o == nil || o.ServiceTier == nil {
		var ret LLMObsCustomPricingServiceTier
		return ret
	}
	return *o.ServiceTier
}

// GetServiceTierOk returns a tuple with the ServiceTier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetServiceTierOk() (*LLMObsCustomPricingServiceTier, bool) {
	if o == nil || o.ServiceTier == nil {
		return nil, false
	}
	return o.ServiceTier, true
}

// HasServiceTier returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasServiceTier() bool {
	return o != nil && o.ServiceTier != nil
}

// SetServiceTier gets a reference to the given LLMObsCustomPricingServiceTier and assigns it to the ServiceTier field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetServiceTier(v LLMObsCustomPricingServiceTier) {
	o.ServiceTier = &v
}

// GetStorageSearchKcall returns the StorageSearchKcall field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetStorageSearchKcall() float64 {
	if o == nil || o.StorageSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.StorageSearchKcall.Get()
}

// GetStorageSearchKcallOk returns a tuple with the StorageSearchKcall field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetStorageSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.StorageSearchKcall.Get(), o.StorageSearchKcall.IsSet()
}

// HasStorageSearchKcall returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasStorageSearchKcall() bool {
	return o != nil && o.StorageSearchKcall.IsSet()
}

// SetStorageSearchKcall gets a reference to the given datadog.NullableFloat64 and assigns it to the StorageSearchKcall field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetStorageSearchKcall(v float64) {
	o.StorageSearchKcall.Set(&v)
}

// SetStorageSearchKcallNil sets the value for StorageSearchKcall to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetStorageSearchKcallNil() {
	o.StorageSearchKcall.Set(nil)
}

// UnsetStorageSearchKcall ensures that no value is present for StorageSearchKcall, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetStorageSearchKcall() {
	o.StorageSearchKcall.Unset()
}

// GetWebSearchKcall returns the WebSearchKcall field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetWebSearchKcall() float64 {
	if o == nil || o.WebSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.WebSearchKcall.Get()
}

// GetWebSearchKcallOk returns a tuple with the WebSearchKcall field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleUpdateAttributes) GetWebSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.WebSearchKcall.Get(), o.WebSearchKcall.IsSet()
}

// HasWebSearchKcall returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleUpdateAttributes) HasWebSearchKcall() bool {
	return o != nil && o.WebSearchKcall.IsSet()
}

// SetWebSearchKcall gets a reference to the given datadog.NullableFloat64 and assigns it to the WebSearchKcall field.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetWebSearchKcall(v float64) {
	o.WebSearchKcall.Set(&v)
}

// SetWebSearchKcallNil sets the value for WebSearchKcall to be an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) SetWebSearchKcallNil() {
	o.WebSearchKcall.Set(nil)
}

// UnsetWebSearchKcall ensures that no value is present for WebSearchKcall, not even an explicit nil.
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnsetWebSearchKcall() {
	o.WebSearchKcall.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingRuleUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AppliesToTools.IsSet() {
		toSerialize["applies_to_tools"] = o.AppliesToTools.Get()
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
	if o.ProviderId.IsSet() {
		toSerialize["provider_id"] = o.ProviderId.Get()
	}
	if o.RuleType != nil {
		toSerialize["rule_type"] = o.RuleType
	}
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
func (o *LLMObsCustomPricingRuleUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AppliesToTools     datadog.NullableBool                  `json:"applies_to_tools,omitempty"`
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
		ProviderId         datadog.NullableString                `json:"provider_id,omitempty"`
		RuleType           *LLMObsCustomPricingRuleKind          `json:"rule_type,omitempty"`
		ServiceTier        *LLMObsCustomPricingServiceTier       `json:"service_tier,omitempty"`
		StorageSearchKcall datadog.NullableFloat64               `json:"storage_search_kcall,omitempty"`
		WebSearchKcall     datadog.NullableFloat64               `json:"web_search_kcall,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	o.ProviderId = all.ProviderId
	if all.RuleType != nil && !all.RuleType.IsValid() {
		hasInvalidField = true
	} else {
		o.RuleType = all.RuleType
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
