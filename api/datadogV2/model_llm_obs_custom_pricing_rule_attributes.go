// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingRuleAttributes Attributes of a stored custom pricing rule. A rate that is `null` isn't set by the rule,
// so spans fall back to the next matching rule or the public rate.
type LLMObsCustomPricingRuleAttributes struct {
	// Whether the multiplier also applies to tool call rates.
	AppliesToTools bool `json:"applies_to_tools"`
	// Cached audio input rate, in USD per 1M tokens.
	CacheAudioReadMtok datadog.NullableFloat64 `json:"cache_audio_read_mtok"`
	// Cached image input rate, in USD per 1M tokens.
	CacheImageReadMtok datadog.NullableFloat64 `json:"cache_image_read_mtok"`
	// Cache-read input rate, in USD per 1M tokens.
	CacheReadInputMtok datadog.NullableFloat64 `json:"cache_read_input_mtok"`
	// Cache-write input rate, in USD per 1M tokens.
	CacheWriteMtok datadog.NullableFloat64 `json:"cache_write_mtok"`
	// When the rule was created.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the user who created the rule.
	CreatedBy uuid.UUID `json:"created_by"`
	// Long-context tiers, in strictly increasing `min_input_tokens` order. At most 10 tiers.
	// Only allowed on `custom_catalog_rates` and `custom_model` rules.
	ExtraTiers []LLMObsCustomPricingTier `json:"extra_tiers"`
	// Audio input rate, in USD per 1M tokens.
	InputAudioMtok datadog.NullableFloat64 `json:"input_audio_mtok"`
	// Image input rate, in USD per 1M tokens.
	InputImageMtok datadog.NullableFloat64 `json:"input_image_mtok"`
	// The lowercase model ID. `null` on `multiplier_for_provider` rules.
	ModelId datadog.NullableString `json:"model_id"`
	// Additional model names that a `custom_model` rule applies to. Set exactly one key:
	// `equals`, `starts_with`, `ends_with`, or `contains` with a non-empty string, or `or`
	// with a flat list of those conditions. Regular expressions, `and`, and nested `or`
	// are not supported. The compact JSON must be at most 1 KiB.
	// Only allowed on `custom_model` rules.
	ModelMatch NullableLLMObsCustomPricingModelMatch `json:"model_match"`
	// Factor applied to the public rates. Set on multiplier rules only.
	Multiplier datadog.NullableFloat64 `json:"multiplier"`
	// Non-cached input rate, in USD per 1M tokens.
	NonCachedInputMtok datadog.NullableFloat64 `json:"non_cached_input_mtok"`
	// Audio output rate, in USD per 1M tokens.
	OutputAudioMtok datadog.NullableFloat64 `json:"output_audio_mtok"`
	// Image output rate, in USD per 1M tokens.
	OutputImageMtok datadog.NullableFloat64 `json:"output_image_mtok"`
	// Output rate, in USD per 1M tokens.
	OutputMtok datadog.NullableFloat64 `json:"output_mtok"`
	// The lowercase provider ID.
	ProviderId string `json:"provider_id"`
	// How the rule prices spans.
	// `multiplier_for_model` scales the public rates of one catalog model.
	// `multiplier_for_provider` scales the public rates of every catalog model from a provider.
	// `custom_catalog_rates` overrides some or all public rates of a catalog model.
	// `custom_model` prices a model that is not in the public catalog.
	RuleType LLMObsCustomPricingRuleKind `json:"rule_type"`
	// The provider service tier the rule applies to. Only `standard` is supported.
	ServiceTier LLMObsCustomPricingServiceTier `json:"service_tier"`
	// Whether the rule still lines up with the public pricing catalog.
	// `active` rules price matching spans. `unmatched` rules name a provider or model that is no
	// longer in the catalog. The rule is kept, but no span resolves to it.
	// `custom_model` rules don't depend on the catalog, so they are always `active`.
	Status LLMObsCustomPricingRuleStatus `json:"status"`
	// Storage search rate, in USD per 1,000 calls.
	StorageSearchKcall datadog.NullableFloat64 `json:"storage_search_kcall"`
	// When the rule was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// UUID of the user who last updated the rule.
	UpdatedBy uuid.UUID `json:"updated_by"`
	// Warnings about the rule, returned on create and update only. For example, the API returns a warning
	// for a `custom_model` rule whose ID the catalog prices as another model, or for a `custom_catalog_rates`
	// rule that sets base rates without `extra_tiers` on a model with public long-context tiers.
	Warnings []string `json:"warnings,omitempty"`
	// Web search rate, in USD per 1,000 calls.
	WebSearchKcall datadog.NullableFloat64 `json:"web_search_kcall"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingRuleAttributes instantiates a new LLMObsCustomPricingRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingRuleAttributes(appliesToTools bool, cacheAudioReadMtok datadog.NullableFloat64, cacheImageReadMtok datadog.NullableFloat64, cacheReadInputMtok datadog.NullableFloat64, cacheWriteMtok datadog.NullableFloat64, createdAt time.Time, createdBy uuid.UUID, extraTiers []LLMObsCustomPricingTier, inputAudioMtok datadog.NullableFloat64, inputImageMtok datadog.NullableFloat64, modelId datadog.NullableString, modelMatch NullableLLMObsCustomPricingModelMatch, multiplier datadog.NullableFloat64, nonCachedInputMtok datadog.NullableFloat64, outputAudioMtok datadog.NullableFloat64, outputImageMtok datadog.NullableFloat64, outputMtok datadog.NullableFloat64, providerId string, ruleType LLMObsCustomPricingRuleKind, serviceTier LLMObsCustomPricingServiceTier, status LLMObsCustomPricingRuleStatus, storageSearchKcall datadog.NullableFloat64, updatedAt time.Time, updatedBy uuid.UUID, webSearchKcall datadog.NullableFloat64) *LLMObsCustomPricingRuleAttributes {
	this := LLMObsCustomPricingRuleAttributes{}
	this.AppliesToTools = appliesToTools
	this.CacheAudioReadMtok = cacheAudioReadMtok
	this.CacheImageReadMtok = cacheImageReadMtok
	this.CacheReadInputMtok = cacheReadInputMtok
	this.CacheWriteMtok = cacheWriteMtok
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.ExtraTiers = extraTiers
	this.InputAudioMtok = inputAudioMtok
	this.InputImageMtok = inputImageMtok
	this.ModelId = modelId
	this.ModelMatch = modelMatch
	this.Multiplier = multiplier
	this.NonCachedInputMtok = nonCachedInputMtok
	this.OutputAudioMtok = outputAudioMtok
	this.OutputImageMtok = outputImageMtok
	this.OutputMtok = outputMtok
	this.ProviderId = providerId
	this.RuleType = ruleType
	this.ServiceTier = serviceTier
	this.Status = status
	this.StorageSearchKcall = storageSearchKcall
	this.UpdatedAt = updatedAt
	this.UpdatedBy = updatedBy
	this.WebSearchKcall = webSearchKcall
	return &this
}

// NewLLMObsCustomPricingRuleAttributesWithDefaults instantiates a new LLMObsCustomPricingRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingRuleAttributesWithDefaults() *LLMObsCustomPricingRuleAttributes {
	this := LLMObsCustomPricingRuleAttributes{}
	var serviceTier LLMObsCustomPricingServiceTier = LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD
	this.ServiceTier = serviceTier
	return &this
}

// GetAppliesToTools returns the AppliesToTools field value.
func (o *LLMObsCustomPricingRuleAttributes) GetAppliesToTools() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.AppliesToTools
}

// GetAppliesToToolsOk returns a tuple with the AppliesToTools field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetAppliesToToolsOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AppliesToTools, true
}

// SetAppliesToTools sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetAppliesToTools(v bool) {
	o.AppliesToTools = v
}

// GetCacheAudioReadMtok returns the CacheAudioReadMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheAudioReadMtok() float64 {
	if o == nil || o.CacheAudioReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheAudioReadMtok.Get()
}

// GetCacheAudioReadMtokOk returns a tuple with the CacheAudioReadMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheAudioReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheAudioReadMtok.Get(), o.CacheAudioReadMtok.IsSet()
}

// SetCacheAudioReadMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetCacheAudioReadMtok(v float64) {
	o.CacheAudioReadMtok.Set(&v)
}

// GetCacheImageReadMtok returns the CacheImageReadMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheImageReadMtok() float64 {
	if o == nil || o.CacheImageReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheImageReadMtok.Get()
}

// GetCacheImageReadMtokOk returns a tuple with the CacheImageReadMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheImageReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheImageReadMtok.Get(), o.CacheImageReadMtok.IsSet()
}

// SetCacheImageReadMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetCacheImageReadMtok(v float64) {
	o.CacheImageReadMtok.Set(&v)
}

// GetCacheReadInputMtok returns the CacheReadInputMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheReadInputMtok() float64 {
	if o == nil || o.CacheReadInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheReadInputMtok.Get()
}

// GetCacheReadInputMtokOk returns a tuple with the CacheReadInputMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheReadInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheReadInputMtok.Get(), o.CacheReadInputMtok.IsSet()
}

// SetCacheReadInputMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetCacheReadInputMtok(v float64) {
	o.CacheReadInputMtok.Set(&v)
}

// GetCacheWriteMtok returns the CacheWriteMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheWriteMtok() float64 {
	if o == nil || o.CacheWriteMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheWriteMtok.Get()
}

// GetCacheWriteMtokOk returns a tuple with the CacheWriteMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetCacheWriteMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheWriteMtok.Get(), o.CacheWriteMtok.IsSet()
}

// SetCacheWriteMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetCacheWriteMtok(v float64) {
	o.CacheWriteMtok.Set(&v)
}

// GetCreatedAt returns the CreatedAt field value.
func (o *LLMObsCustomPricingRuleAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *LLMObsCustomPricingRuleAttributes) GetCreatedBy() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetCreatedByOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetCreatedBy(v uuid.UUID) {
	o.CreatedBy = v
}

// GetExtraTiers returns the ExtraTiers field value.
func (o *LLMObsCustomPricingRuleAttributes) GetExtraTiers() []LLMObsCustomPricingTier {
	if o == nil {
		var ret []LLMObsCustomPricingTier
		return ret
	}
	return o.ExtraTiers
}

// GetExtraTiersOk returns a tuple with the ExtraTiers field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetExtraTiersOk() (*[]LLMObsCustomPricingTier, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExtraTiers, true
}

// SetExtraTiers sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetExtraTiers(v []LLMObsCustomPricingTier) {
	o.ExtraTiers = v
}

// GetInputAudioMtok returns the InputAudioMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetInputAudioMtok() float64 {
	if o == nil || o.InputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputAudioMtok.Get()
}

// GetInputAudioMtokOk returns a tuple with the InputAudioMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetInputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputAudioMtok.Get(), o.InputAudioMtok.IsSet()
}

// SetInputAudioMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetInputAudioMtok(v float64) {
	o.InputAudioMtok.Set(&v)
}

// GetInputImageMtok returns the InputImageMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetInputImageMtok() float64 {
	if o == nil || o.InputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputImageMtok.Get()
}

// GetInputImageMtokOk returns a tuple with the InputImageMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetInputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputImageMtok.Get(), o.InputImageMtok.IsSet()
}

// SetInputImageMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetInputImageMtok(v float64) {
	o.InputImageMtok.Set(&v)
}

// GetModelId returns the ModelId field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetModelId() string {
	if o == nil || o.ModelId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ModelId.Get()
}

// GetModelIdOk returns a tuple with the ModelId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetModelIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelId.Get(), o.ModelId.IsSet()
}

// SetModelId sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetModelId(v string) {
	o.ModelId.Set(&v)
}

// GetModelMatch returns the ModelMatch field value.
// If the value is explicit nil, the zero value for LLMObsCustomPricingModelMatch will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetModelMatch() LLMObsCustomPricingModelMatch {
	if o == nil || o.ModelMatch.Get() == nil {
		var ret LLMObsCustomPricingModelMatch
		return ret
	}
	return *o.ModelMatch.Get()
}

// GetModelMatchOk returns a tuple with the ModelMatch field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetModelMatchOk() (*LLMObsCustomPricingModelMatch, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModelMatch.Get(), o.ModelMatch.IsSet()
}

// SetModelMatch sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetModelMatch(v LLMObsCustomPricingModelMatch) {
	o.ModelMatch.Set(&v)
}

// GetMultiplier returns the Multiplier field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetMultiplier() float64 {
	if o == nil || o.Multiplier.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Multiplier.Get()
}

// GetMultiplierOk returns a tuple with the Multiplier field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetMultiplierOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Multiplier.Get(), o.Multiplier.IsSet()
}

// SetMultiplier sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetMultiplier(v float64) {
	o.Multiplier.Set(&v)
}

// GetNonCachedInputMtok returns the NonCachedInputMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetNonCachedInputMtok() float64 {
	if o == nil || o.NonCachedInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.NonCachedInputMtok.Get()
}

// GetNonCachedInputMtokOk returns a tuple with the NonCachedInputMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetNonCachedInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.NonCachedInputMtok.Get(), o.NonCachedInputMtok.IsSet()
}

// SetNonCachedInputMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetNonCachedInputMtok(v float64) {
	o.NonCachedInputMtok.Set(&v)
}

// GetOutputAudioMtok returns the OutputAudioMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetOutputAudioMtok() float64 {
	if o == nil || o.OutputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputAudioMtok.Get()
}

// GetOutputAudioMtokOk returns a tuple with the OutputAudioMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetOutputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputAudioMtok.Get(), o.OutputAudioMtok.IsSet()
}

// SetOutputAudioMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetOutputAudioMtok(v float64) {
	o.OutputAudioMtok.Set(&v)
}

// GetOutputImageMtok returns the OutputImageMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetOutputImageMtok() float64 {
	if o == nil || o.OutputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputImageMtok.Get()
}

// GetOutputImageMtokOk returns a tuple with the OutputImageMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetOutputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputImageMtok.Get(), o.OutputImageMtok.IsSet()
}

// SetOutputImageMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetOutputImageMtok(v float64) {
	o.OutputImageMtok.Set(&v)
}

// GetOutputMtok returns the OutputMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetOutputMtok() float64 {
	if o == nil || o.OutputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputMtok.Get()
}

// GetOutputMtokOk returns a tuple with the OutputMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetOutputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputMtok.Get(), o.OutputMtok.IsSet()
}

// SetOutputMtok sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetOutputMtok(v float64) {
	o.OutputMtok.Set(&v)
}

// GetProviderId returns the ProviderId field value.
func (o *LLMObsCustomPricingRuleAttributes) GetProviderId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetProviderIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderId, true
}

// SetProviderId sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetProviderId(v string) {
	o.ProviderId = v
}

// GetRuleType returns the RuleType field value.
func (o *LLMObsCustomPricingRuleAttributes) GetRuleType() LLMObsCustomPricingRuleKind {
	if o == nil {
		var ret LLMObsCustomPricingRuleKind
		return ret
	}
	return o.RuleType
}

// GetRuleTypeOk returns a tuple with the RuleType field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetRuleTypeOk() (*LLMObsCustomPricingRuleKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleType, true
}

// SetRuleType sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetRuleType(v LLMObsCustomPricingRuleKind) {
	o.RuleType = v
}

// GetServiceTier returns the ServiceTier field value.
func (o *LLMObsCustomPricingRuleAttributes) GetServiceTier() LLMObsCustomPricingServiceTier {
	if o == nil {
		var ret LLMObsCustomPricingServiceTier
		return ret
	}
	return o.ServiceTier
}

// GetServiceTierOk returns a tuple with the ServiceTier field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetServiceTierOk() (*LLMObsCustomPricingServiceTier, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ServiceTier, true
}

// SetServiceTier sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetServiceTier(v LLMObsCustomPricingServiceTier) {
	o.ServiceTier = v
}

// GetStatus returns the Status field value.
func (o *LLMObsCustomPricingRuleAttributes) GetStatus() LLMObsCustomPricingRuleStatus {
	if o == nil {
		var ret LLMObsCustomPricingRuleStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetStatusOk() (*LLMObsCustomPricingRuleStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetStatus(v LLMObsCustomPricingRuleStatus) {
	o.Status = v
}

// GetStorageSearchKcall returns the StorageSearchKcall field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetStorageSearchKcall() float64 {
	if o == nil || o.StorageSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.StorageSearchKcall.Get()
}

// GetStorageSearchKcallOk returns a tuple with the StorageSearchKcall field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetStorageSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.StorageSearchKcall.Get(), o.StorageSearchKcall.IsSet()
}

// SetStorageSearchKcall sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetStorageSearchKcall(v float64) {
	o.StorageSearchKcall.Set(&v)
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *LLMObsCustomPricingRuleAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetUpdatedBy returns the UpdatedBy field value.
func (o *LLMObsCustomPricingRuleAttributes) GetUpdatedBy() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetUpdatedByOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedBy, true
}

// SetUpdatedBy sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetUpdatedBy(v uuid.UUID) {
	o.UpdatedBy = v
}

// GetWarnings returns the Warnings field value if set, zero value otherwise.
func (o *LLMObsCustomPricingRuleAttributes) GetWarnings() []string {
	if o == nil || o.Warnings == nil {
		var ret []string
		return ret
	}
	return o.Warnings
}

// GetWarningsOk returns a tuple with the Warnings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingRuleAttributes) GetWarningsOk() (*[]string, bool) {
	if o == nil || o.Warnings == nil {
		return nil, false
	}
	return &o.Warnings, true
}

// HasWarnings returns a boolean if a field has been set.
func (o *LLMObsCustomPricingRuleAttributes) HasWarnings() bool {
	return o != nil && o.Warnings != nil
}

// SetWarnings gets a reference to the given []string and assigns it to the Warnings field.
func (o *LLMObsCustomPricingRuleAttributes) SetWarnings(v []string) {
	o.Warnings = v
}

// GetWebSearchKcall returns the WebSearchKcall field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetWebSearchKcall() float64 {
	if o == nil || o.WebSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.WebSearchKcall.Get()
}

// GetWebSearchKcallOk returns a tuple with the WebSearchKcall field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingRuleAttributes) GetWebSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.WebSearchKcall.Get(), o.WebSearchKcall.IsSet()
}

// SetWebSearchKcall sets field value.
func (o *LLMObsCustomPricingRuleAttributes) SetWebSearchKcall(v float64) {
	o.WebSearchKcall.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["applies_to_tools"] = o.AppliesToTools
	toSerialize["cache_audio_read_mtok"] = o.CacheAudioReadMtok.Get()
	toSerialize["cache_image_read_mtok"] = o.CacheImageReadMtok.Get()
	toSerialize["cache_read_input_mtok"] = o.CacheReadInputMtok.Get()
	toSerialize["cache_write_mtok"] = o.CacheWriteMtok.Get()
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["extra_tiers"] = o.ExtraTiers
	toSerialize["input_audio_mtok"] = o.InputAudioMtok.Get()
	toSerialize["input_image_mtok"] = o.InputImageMtok.Get()
	toSerialize["model_id"] = o.ModelId.Get()
	toSerialize["model_match"] = o.ModelMatch.Get()
	toSerialize["multiplier"] = o.Multiplier.Get()
	toSerialize["non_cached_input_mtok"] = o.NonCachedInputMtok.Get()
	toSerialize["output_audio_mtok"] = o.OutputAudioMtok.Get()
	toSerialize["output_image_mtok"] = o.OutputImageMtok.Get()
	toSerialize["output_mtok"] = o.OutputMtok.Get()
	toSerialize["provider_id"] = o.ProviderId
	toSerialize["rule_type"] = o.RuleType
	toSerialize["service_tier"] = o.ServiceTier
	toSerialize["status"] = o.Status
	toSerialize["storage_search_kcall"] = o.StorageSearchKcall.Get()
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["updated_by"] = o.UpdatedBy
	if o.Warnings != nil {
		toSerialize["warnings"] = o.Warnings
	}
	toSerialize["web_search_kcall"] = o.WebSearchKcall.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AppliesToTools     *bool                                 `json:"applies_to_tools"`
		CacheAudioReadMtok datadog.NullableFloat64               `json:"cache_audio_read_mtok"`
		CacheImageReadMtok datadog.NullableFloat64               `json:"cache_image_read_mtok"`
		CacheReadInputMtok datadog.NullableFloat64               `json:"cache_read_input_mtok"`
		CacheWriteMtok     datadog.NullableFloat64               `json:"cache_write_mtok"`
		CreatedAt          *time.Time                            `json:"created_at"`
		CreatedBy          *uuid.UUID                            `json:"created_by"`
		ExtraTiers         *[]LLMObsCustomPricingTier            `json:"extra_tiers"`
		InputAudioMtok     datadog.NullableFloat64               `json:"input_audio_mtok"`
		InputImageMtok     datadog.NullableFloat64               `json:"input_image_mtok"`
		ModelId            datadog.NullableString                `json:"model_id"`
		ModelMatch         NullableLLMObsCustomPricingModelMatch `json:"model_match"`
		Multiplier         datadog.NullableFloat64               `json:"multiplier"`
		NonCachedInputMtok datadog.NullableFloat64               `json:"non_cached_input_mtok"`
		OutputAudioMtok    datadog.NullableFloat64               `json:"output_audio_mtok"`
		OutputImageMtok    datadog.NullableFloat64               `json:"output_image_mtok"`
		OutputMtok         datadog.NullableFloat64               `json:"output_mtok"`
		ProviderId         *string                               `json:"provider_id"`
		RuleType           *LLMObsCustomPricingRuleKind          `json:"rule_type"`
		ServiceTier        *LLMObsCustomPricingServiceTier       `json:"service_tier"`
		Status             *LLMObsCustomPricingRuleStatus        `json:"status"`
		StorageSearchKcall datadog.NullableFloat64               `json:"storage_search_kcall"`
		UpdatedAt          *time.Time                            `json:"updated_at"`
		UpdatedBy          *uuid.UUID                            `json:"updated_by"`
		Warnings           []string                              `json:"warnings,omitempty"`
		WebSearchKcall     datadog.NullableFloat64               `json:"web_search_kcall"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AppliesToTools == nil {
		return fmt.Errorf("required field applies_to_tools missing")
	}
	if !all.CacheAudioReadMtok.IsSet() {
		return fmt.Errorf("required field cache_audio_read_mtok missing")
	}
	if !all.CacheImageReadMtok.IsSet() {
		return fmt.Errorf("required field cache_image_read_mtok missing")
	}
	if !all.CacheReadInputMtok.IsSet() {
		return fmt.Errorf("required field cache_read_input_mtok missing")
	}
	if !all.CacheWriteMtok.IsSet() {
		return fmt.Errorf("required field cache_write_mtok missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.ExtraTiers == nil {
		return fmt.Errorf("required field extra_tiers missing")
	}
	if !all.InputAudioMtok.IsSet() {
		return fmt.Errorf("required field input_audio_mtok missing")
	}
	if !all.InputImageMtok.IsSet() {
		return fmt.Errorf("required field input_image_mtok missing")
	}
	if !all.ModelId.IsSet() {
		return fmt.Errorf("required field model_id missing")
	}
	if !all.ModelMatch.IsSet() {
		return fmt.Errorf("required field model_match missing")
	}
	if !all.Multiplier.IsSet() {
		return fmt.Errorf("required field multiplier missing")
	}
	if !all.NonCachedInputMtok.IsSet() {
		return fmt.Errorf("required field non_cached_input_mtok missing")
	}
	if !all.OutputAudioMtok.IsSet() {
		return fmt.Errorf("required field output_audio_mtok missing")
	}
	if !all.OutputImageMtok.IsSet() {
		return fmt.Errorf("required field output_image_mtok missing")
	}
	if !all.OutputMtok.IsSet() {
		return fmt.Errorf("required field output_mtok missing")
	}
	if all.ProviderId == nil {
		return fmt.Errorf("required field provider_id missing")
	}
	if all.RuleType == nil {
		return fmt.Errorf("required field rule_type missing")
	}
	if all.ServiceTier == nil {
		return fmt.Errorf("required field service_tier missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if !all.StorageSearchKcall.IsSet() {
		return fmt.Errorf("required field storage_search_kcall missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	if all.UpdatedBy == nil {
		return fmt.Errorf("required field updated_by missing")
	}
	if !all.WebSearchKcall.IsSet() {
		return fmt.Errorf("required field web_search_kcall missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"applies_to_tools", "cache_audio_read_mtok", "cache_image_read_mtok", "cache_read_input_mtok", "cache_write_mtok", "created_at", "created_by", "extra_tiers", "input_audio_mtok", "input_image_mtok", "model_id", "model_match", "multiplier", "non_cached_input_mtok", "output_audio_mtok", "output_image_mtok", "output_mtok", "provider_id", "rule_type", "service_tier", "status", "storage_search_kcall", "updated_at", "updated_by", "warnings", "web_search_kcall"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AppliesToTools = *all.AppliesToTools
	o.CacheAudioReadMtok = all.CacheAudioReadMtok
	o.CacheImageReadMtok = all.CacheImageReadMtok
	o.CacheReadInputMtok = all.CacheReadInputMtok
	o.CacheWriteMtok = all.CacheWriteMtok
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.ExtraTiers = *all.ExtraTiers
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
	if !all.ServiceTier.IsValid() {
		hasInvalidField = true
	} else {
		o.ServiceTier = *all.ServiceTier
	}
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.StorageSearchKcall = all.StorageSearchKcall
	o.UpdatedAt = *all.UpdatedAt
	o.UpdatedBy = *all.UpdatedBy
	o.Warnings = all.Warnings
	o.WebSearchKcall = all.WebSearchKcall

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
