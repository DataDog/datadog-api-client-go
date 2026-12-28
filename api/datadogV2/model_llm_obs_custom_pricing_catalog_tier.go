// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingCatalogTier Public rates of a catalog model for an input token range. A rate that is `null` isn't
// defined in the catalog.
type LLMObsCustomPricingCatalogTier struct {
	// Cached audio input rate, in USD per 1M tokens.
	CacheAudioReadMtok datadog.NullableFloat64 `json:"cache_audio_read_mtok"`
	// Cached image input rate, in USD per 1M tokens.
	CacheImageReadMtok datadog.NullableFloat64 `json:"cache_image_read_mtok"`
	// Cache-read input rate, in USD per 1M tokens.
	CacheReadInputMtok datadog.NullableFloat64 `json:"cache_read_input_mtok"`
	// Cache-write input rate, in USD per 1M tokens.
	CacheWriteMtok datadog.NullableFloat64 `json:"cache_write_mtok"`
	// Audio input rate, in USD per 1M tokens.
	InputAudioMtok datadog.NullableFloat64 `json:"input_audio_mtok"`
	// Image input rate, in USD per 1M tokens.
	InputImageMtok datadog.NullableFloat64 `json:"input_image_mtok"`
	// The input token count up to which the tier applies. `null` for the last tier.
	MaxInputTokens datadog.NullableInt64 `json:"max_input_tokens"`
	// The input token count from which the tier applies.
	MinInputTokens int64 `json:"min_input_tokens"`
	// Non-cached input rate, in USD per 1M tokens.
	NonCachedInputMtok float64 `json:"non_cached_input_mtok"`
	// Audio output rate, in USD per 1M tokens.
	OutputAudioMtok datadog.NullableFloat64 `json:"output_audio_mtok"`
	// Image output rate, in USD per 1M tokens.
	OutputImageMtok datadog.NullableFloat64 `json:"output_image_mtok"`
	// Output rate, in USD per 1M tokens.
	OutputMtok float64 `json:"output_mtok"`
	// Storage search rate, in USD per 1,000 calls.
	StorageSearchKcall datadog.NullableFloat64 `json:"storage_search_kcall"`
	// Web search rate, in USD per 1,000 calls.
	WebSearchKcall datadog.NullableFloat64 `json:"web_search_kcall"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingCatalogTier instantiates a new LLMObsCustomPricingCatalogTier object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingCatalogTier(cacheAudioReadMtok datadog.NullableFloat64, cacheImageReadMtok datadog.NullableFloat64, cacheReadInputMtok datadog.NullableFloat64, cacheWriteMtok datadog.NullableFloat64, inputAudioMtok datadog.NullableFloat64, inputImageMtok datadog.NullableFloat64, maxInputTokens datadog.NullableInt64, minInputTokens int64, nonCachedInputMtok float64, outputAudioMtok datadog.NullableFloat64, outputImageMtok datadog.NullableFloat64, outputMtok float64, storageSearchKcall datadog.NullableFloat64, webSearchKcall datadog.NullableFloat64) *LLMObsCustomPricingCatalogTier {
	this := LLMObsCustomPricingCatalogTier{}
	this.CacheAudioReadMtok = cacheAudioReadMtok
	this.CacheImageReadMtok = cacheImageReadMtok
	this.CacheReadInputMtok = cacheReadInputMtok
	this.CacheWriteMtok = cacheWriteMtok
	this.InputAudioMtok = inputAudioMtok
	this.InputImageMtok = inputImageMtok
	this.MaxInputTokens = maxInputTokens
	this.MinInputTokens = minInputTokens
	this.NonCachedInputMtok = nonCachedInputMtok
	this.OutputAudioMtok = outputAudioMtok
	this.OutputImageMtok = outputImageMtok
	this.OutputMtok = outputMtok
	this.StorageSearchKcall = storageSearchKcall
	this.WebSearchKcall = webSearchKcall
	return &this
}

// NewLLMObsCustomPricingCatalogTierWithDefaults instantiates a new LLMObsCustomPricingCatalogTier object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingCatalogTierWithDefaults() *LLMObsCustomPricingCatalogTier {
	this := LLMObsCustomPricingCatalogTier{}
	return &this
}

// GetCacheAudioReadMtok returns the CacheAudioReadMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheAudioReadMtok() float64 {
	if o == nil || o.CacheAudioReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheAudioReadMtok.Get()
}

// GetCacheAudioReadMtokOk returns a tuple with the CacheAudioReadMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheAudioReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheAudioReadMtok.Get(), o.CacheAudioReadMtok.IsSet()
}

// SetCacheAudioReadMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetCacheAudioReadMtok(v float64) {
	o.CacheAudioReadMtok.Set(&v)
}

// GetCacheImageReadMtok returns the CacheImageReadMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheImageReadMtok() float64 {
	if o == nil || o.CacheImageReadMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheImageReadMtok.Get()
}

// GetCacheImageReadMtokOk returns a tuple with the CacheImageReadMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheImageReadMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheImageReadMtok.Get(), o.CacheImageReadMtok.IsSet()
}

// SetCacheImageReadMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetCacheImageReadMtok(v float64) {
	o.CacheImageReadMtok.Set(&v)
}

// GetCacheReadInputMtok returns the CacheReadInputMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheReadInputMtok() float64 {
	if o == nil || o.CacheReadInputMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheReadInputMtok.Get()
}

// GetCacheReadInputMtokOk returns a tuple with the CacheReadInputMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheReadInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheReadInputMtok.Get(), o.CacheReadInputMtok.IsSet()
}

// SetCacheReadInputMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetCacheReadInputMtok(v float64) {
	o.CacheReadInputMtok.Set(&v)
}

// GetCacheWriteMtok returns the CacheWriteMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheWriteMtok() float64 {
	if o == nil || o.CacheWriteMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CacheWriteMtok.Get()
}

// GetCacheWriteMtokOk returns a tuple with the CacheWriteMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetCacheWriteMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CacheWriteMtok.Get(), o.CacheWriteMtok.IsSet()
}

// SetCacheWriteMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetCacheWriteMtok(v float64) {
	o.CacheWriteMtok.Set(&v)
}

// GetInputAudioMtok returns the InputAudioMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetInputAudioMtok() float64 {
	if o == nil || o.InputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputAudioMtok.Get()
}

// GetInputAudioMtokOk returns a tuple with the InputAudioMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetInputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputAudioMtok.Get(), o.InputAudioMtok.IsSet()
}

// SetInputAudioMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetInputAudioMtok(v float64) {
	o.InputAudioMtok.Set(&v)
}

// GetInputImageMtok returns the InputImageMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetInputImageMtok() float64 {
	if o == nil || o.InputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.InputImageMtok.Get()
}

// GetInputImageMtokOk returns a tuple with the InputImageMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetInputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.InputImageMtok.Get(), o.InputImageMtok.IsSet()
}

// SetInputImageMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetInputImageMtok(v float64) {
	o.InputImageMtok.Set(&v)
}

// GetMaxInputTokens returns the MaxInputTokens field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetMaxInputTokens() int64 {
	if o == nil || o.MaxInputTokens.Get() == nil {
		var ret int64
		return ret
	}
	return *o.MaxInputTokens.Get()
}

// GetMaxInputTokensOk returns a tuple with the MaxInputTokens field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetMaxInputTokensOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.MaxInputTokens.Get(), o.MaxInputTokens.IsSet()
}

// SetMaxInputTokens sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetMaxInputTokens(v int64) {
	o.MaxInputTokens.Set(&v)
}

// GetMinInputTokens returns the MinInputTokens field value.
func (o *LLMObsCustomPricingCatalogTier) GetMinInputTokens() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MinInputTokens
}

// GetMinInputTokensOk returns a tuple with the MinInputTokens field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogTier) GetMinInputTokensOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MinInputTokens, true
}

// SetMinInputTokens sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetMinInputTokens(v int64) {
	o.MinInputTokens = v
}

// GetNonCachedInputMtok returns the NonCachedInputMtok field value.
func (o *LLMObsCustomPricingCatalogTier) GetNonCachedInputMtok() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.NonCachedInputMtok
}

// GetNonCachedInputMtokOk returns a tuple with the NonCachedInputMtok field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogTier) GetNonCachedInputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NonCachedInputMtok, true
}

// SetNonCachedInputMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetNonCachedInputMtok(v float64) {
	o.NonCachedInputMtok = v
}

// GetOutputAudioMtok returns the OutputAudioMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetOutputAudioMtok() float64 {
	if o == nil || o.OutputAudioMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputAudioMtok.Get()
}

// GetOutputAudioMtokOk returns a tuple with the OutputAudioMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetOutputAudioMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputAudioMtok.Get(), o.OutputAudioMtok.IsSet()
}

// SetOutputAudioMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetOutputAudioMtok(v float64) {
	o.OutputAudioMtok.Set(&v)
}

// GetOutputImageMtok returns the OutputImageMtok field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetOutputImageMtok() float64 {
	if o == nil || o.OutputImageMtok.Get() == nil {
		var ret float64
		return ret
	}
	return *o.OutputImageMtok.Get()
}

// GetOutputImageMtokOk returns a tuple with the OutputImageMtok field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetOutputImageMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.OutputImageMtok.Get(), o.OutputImageMtok.IsSet()
}

// SetOutputImageMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetOutputImageMtok(v float64) {
	o.OutputImageMtok.Set(&v)
}

// GetOutputMtok returns the OutputMtok field value.
func (o *LLMObsCustomPricingCatalogTier) GetOutputMtok() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.OutputMtok
}

// GetOutputMtokOk returns a tuple with the OutputMtok field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogTier) GetOutputMtokOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OutputMtok, true
}

// SetOutputMtok sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetOutputMtok(v float64) {
	o.OutputMtok = v
}

// GetStorageSearchKcall returns the StorageSearchKcall field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetStorageSearchKcall() float64 {
	if o == nil || o.StorageSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.StorageSearchKcall.Get()
}

// GetStorageSearchKcallOk returns a tuple with the StorageSearchKcall field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetStorageSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.StorageSearchKcall.Get(), o.StorageSearchKcall.IsSet()
}

// SetStorageSearchKcall sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetStorageSearchKcall(v float64) {
	o.StorageSearchKcall.Set(&v)
}

// GetWebSearchKcall returns the WebSearchKcall field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetWebSearchKcall() float64 {
	if o == nil || o.WebSearchKcall.Get() == nil {
		var ret float64
		return ret
	}
	return *o.WebSearchKcall.Get()
}

// GetWebSearchKcallOk returns a tuple with the WebSearchKcall field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *LLMObsCustomPricingCatalogTier) GetWebSearchKcallOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.WebSearchKcall.Get(), o.WebSearchKcall.IsSet()
}

// SetWebSearchKcall sets field value.
func (o *LLMObsCustomPricingCatalogTier) SetWebSearchKcall(v float64) {
	o.WebSearchKcall.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingCatalogTier) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["cache_audio_read_mtok"] = o.CacheAudioReadMtok.Get()
	toSerialize["cache_image_read_mtok"] = o.CacheImageReadMtok.Get()
	toSerialize["cache_read_input_mtok"] = o.CacheReadInputMtok.Get()
	toSerialize["cache_write_mtok"] = o.CacheWriteMtok.Get()
	toSerialize["input_audio_mtok"] = o.InputAudioMtok.Get()
	toSerialize["input_image_mtok"] = o.InputImageMtok.Get()
	toSerialize["max_input_tokens"] = o.MaxInputTokens.Get()
	toSerialize["min_input_tokens"] = o.MinInputTokens
	toSerialize["non_cached_input_mtok"] = o.NonCachedInputMtok
	toSerialize["output_audio_mtok"] = o.OutputAudioMtok.Get()
	toSerialize["output_image_mtok"] = o.OutputImageMtok.Get()
	toSerialize["output_mtok"] = o.OutputMtok
	toSerialize["storage_search_kcall"] = o.StorageSearchKcall.Get()
	toSerialize["web_search_kcall"] = o.WebSearchKcall.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingCatalogTier) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CacheAudioReadMtok datadog.NullableFloat64 `json:"cache_audio_read_mtok"`
		CacheImageReadMtok datadog.NullableFloat64 `json:"cache_image_read_mtok"`
		CacheReadInputMtok datadog.NullableFloat64 `json:"cache_read_input_mtok"`
		CacheWriteMtok     datadog.NullableFloat64 `json:"cache_write_mtok"`
		InputAudioMtok     datadog.NullableFloat64 `json:"input_audio_mtok"`
		InputImageMtok     datadog.NullableFloat64 `json:"input_image_mtok"`
		MaxInputTokens     datadog.NullableInt64   `json:"max_input_tokens"`
		MinInputTokens     *int64                  `json:"min_input_tokens"`
		NonCachedInputMtok *float64                `json:"non_cached_input_mtok"`
		OutputAudioMtok    datadog.NullableFloat64 `json:"output_audio_mtok"`
		OutputImageMtok    datadog.NullableFloat64 `json:"output_image_mtok"`
		OutputMtok         *float64                `json:"output_mtok"`
		StorageSearchKcall datadog.NullableFloat64 `json:"storage_search_kcall"`
		WebSearchKcall     datadog.NullableFloat64 `json:"web_search_kcall"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	if !all.InputAudioMtok.IsSet() {
		return fmt.Errorf("required field input_audio_mtok missing")
	}
	if !all.InputImageMtok.IsSet() {
		return fmt.Errorf("required field input_image_mtok missing")
	}
	if !all.MaxInputTokens.IsSet() {
		return fmt.Errorf("required field max_input_tokens missing")
	}
	if all.MinInputTokens == nil {
		return fmt.Errorf("required field min_input_tokens missing")
	}
	if all.NonCachedInputMtok == nil {
		return fmt.Errorf("required field non_cached_input_mtok missing")
	}
	if !all.OutputAudioMtok.IsSet() {
		return fmt.Errorf("required field output_audio_mtok missing")
	}
	if !all.OutputImageMtok.IsSet() {
		return fmt.Errorf("required field output_image_mtok missing")
	}
	if all.OutputMtok == nil {
		return fmt.Errorf("required field output_mtok missing")
	}
	if !all.StorageSearchKcall.IsSet() {
		return fmt.Errorf("required field storage_search_kcall missing")
	}
	if !all.WebSearchKcall.IsSet() {
		return fmt.Errorf("required field web_search_kcall missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cache_audio_read_mtok", "cache_image_read_mtok", "cache_read_input_mtok", "cache_write_mtok", "input_audio_mtok", "input_image_mtok", "max_input_tokens", "min_input_tokens", "non_cached_input_mtok", "output_audio_mtok", "output_image_mtok", "output_mtok", "storage_search_kcall", "web_search_kcall"})
	} else {
		return err
	}
	o.CacheAudioReadMtok = all.CacheAudioReadMtok
	o.CacheImageReadMtok = all.CacheImageReadMtok
	o.CacheReadInputMtok = all.CacheReadInputMtok
	o.CacheWriteMtok = all.CacheWriteMtok
	o.InputAudioMtok = all.InputAudioMtok
	o.InputImageMtok = all.InputImageMtok
	o.MaxInputTokens = all.MaxInputTokens
	o.MinInputTokens = *all.MinInputTokens
	o.NonCachedInputMtok = *all.NonCachedInputMtok
	o.OutputAudioMtok = all.OutputAudioMtok
	o.OutputImageMtok = all.OutputImageMtok
	o.OutputMtok = *all.OutputMtok
	o.StorageSearchKcall = all.StorageSearchKcall
	o.WebSearchKcall = all.WebSearchKcall

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
