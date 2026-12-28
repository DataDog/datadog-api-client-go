// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingTier Rates that apply from `min_input_tokens` input tokens up to the next tier.
// A rate left out is not set by the tier. Set at least one rate.
type LLMObsCustomPricingTier struct {
	// Cached audio input rate, in USD per 1M tokens.
	CacheAudioReadMtok *float64 `json:"cache_audio_read_mtok,omitempty"`
	// Cached image input rate, in USD per 1M tokens.
	CacheImageReadMtok *float64 `json:"cache_image_read_mtok,omitempty"`
	// Cache-read input rate, in USD per 1M tokens.
	CacheReadInputMtok *float64 `json:"cache_read_input_mtok,omitempty"`
	// Cache-write input rate, in USD per 1M tokens.
	CacheWriteMtok *float64 `json:"cache_write_mtok,omitempty"`
	// Audio input rate, in USD per 1M tokens.
	InputAudioMtok *float64 `json:"input_audio_mtok,omitempty"`
	// Image input rate, in USD per 1M tokens.
	InputImageMtok *float64 `json:"input_image_mtok,omitempty"`
	// The input token count from which the tier applies. Must be greater than 0
	// and greater than the previous tier's `min_input_tokens`.
	MinInputTokens int64 `json:"min_input_tokens"`
	// Non-cached input rate, in USD per 1M tokens.
	NonCachedInputMtok *float64 `json:"non_cached_input_mtok,omitempty"`
	// Audio output rate, in USD per 1M tokens.
	OutputAudioMtok *float64 `json:"output_audio_mtok,omitempty"`
	// Image output rate, in USD per 1M tokens.
	OutputImageMtok *float64 `json:"output_image_mtok,omitempty"`
	// Output rate, in USD per 1M tokens.
	OutputMtok *float64 `json:"output_mtok,omitempty"`
	// Storage search rate, in USD per 1,000 calls.
	StorageSearchKcall *float64 `json:"storage_search_kcall,omitempty"`
	// Web search rate, in USD per 1,000 calls.
	WebSearchKcall *float64 `json:"web_search_kcall,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingTier instantiates a new LLMObsCustomPricingTier object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingTier(minInputTokens int64) *LLMObsCustomPricingTier {
	this := LLMObsCustomPricingTier{}
	this.MinInputTokens = minInputTokens
	return &this
}

// NewLLMObsCustomPricingTierWithDefaults instantiates a new LLMObsCustomPricingTier object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingTierWithDefaults() *LLMObsCustomPricingTier {
	this := LLMObsCustomPricingTier{}
	return &this
}

// GetCacheAudioReadMtok returns the CacheAudioReadMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetCacheAudioReadMtok() float64 {
	if o == nil || o.CacheAudioReadMtok == nil {
		var ret float64
		return ret
	}
	return *o.CacheAudioReadMtok
}

// GetCacheAudioReadMtokOk returns a tuple with the CacheAudioReadMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetCacheAudioReadMtokOk() (*float64, bool) {
	if o == nil || o.CacheAudioReadMtok == nil {
		return nil, false
	}
	return o.CacheAudioReadMtok, true
}

// HasCacheAudioReadMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasCacheAudioReadMtok() bool {
	return o != nil && o.CacheAudioReadMtok != nil
}

// SetCacheAudioReadMtok gets a reference to the given float64 and assigns it to the CacheAudioReadMtok field.
func (o *LLMObsCustomPricingTier) SetCacheAudioReadMtok(v float64) {
	o.CacheAudioReadMtok = &v
}

// GetCacheImageReadMtok returns the CacheImageReadMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetCacheImageReadMtok() float64 {
	if o == nil || o.CacheImageReadMtok == nil {
		var ret float64
		return ret
	}
	return *o.CacheImageReadMtok
}

// GetCacheImageReadMtokOk returns a tuple with the CacheImageReadMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetCacheImageReadMtokOk() (*float64, bool) {
	if o == nil || o.CacheImageReadMtok == nil {
		return nil, false
	}
	return o.CacheImageReadMtok, true
}

// HasCacheImageReadMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasCacheImageReadMtok() bool {
	return o != nil && o.CacheImageReadMtok != nil
}

// SetCacheImageReadMtok gets a reference to the given float64 and assigns it to the CacheImageReadMtok field.
func (o *LLMObsCustomPricingTier) SetCacheImageReadMtok(v float64) {
	o.CacheImageReadMtok = &v
}

// GetCacheReadInputMtok returns the CacheReadInputMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetCacheReadInputMtok() float64 {
	if o == nil || o.CacheReadInputMtok == nil {
		var ret float64
		return ret
	}
	return *o.CacheReadInputMtok
}

// GetCacheReadInputMtokOk returns a tuple with the CacheReadInputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetCacheReadInputMtokOk() (*float64, bool) {
	if o == nil || o.CacheReadInputMtok == nil {
		return nil, false
	}
	return o.CacheReadInputMtok, true
}

// HasCacheReadInputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasCacheReadInputMtok() bool {
	return o != nil && o.CacheReadInputMtok != nil
}

// SetCacheReadInputMtok gets a reference to the given float64 and assigns it to the CacheReadInputMtok field.
func (o *LLMObsCustomPricingTier) SetCacheReadInputMtok(v float64) {
	o.CacheReadInputMtok = &v
}

// GetCacheWriteMtok returns the CacheWriteMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetCacheWriteMtok() float64 {
	if o == nil || o.CacheWriteMtok == nil {
		var ret float64
		return ret
	}
	return *o.CacheWriteMtok
}

// GetCacheWriteMtokOk returns a tuple with the CacheWriteMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetCacheWriteMtokOk() (*float64, bool) {
	if o == nil || o.CacheWriteMtok == nil {
		return nil, false
	}
	return o.CacheWriteMtok, true
}

// HasCacheWriteMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasCacheWriteMtok() bool {
	return o != nil && o.CacheWriteMtok != nil
}

// SetCacheWriteMtok gets a reference to the given float64 and assigns it to the CacheWriteMtok field.
func (o *LLMObsCustomPricingTier) SetCacheWriteMtok(v float64) {
	o.CacheWriteMtok = &v
}

// GetInputAudioMtok returns the InputAudioMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetInputAudioMtok() float64 {
	if o == nil || o.InputAudioMtok == nil {
		var ret float64
		return ret
	}
	return *o.InputAudioMtok
}

// GetInputAudioMtokOk returns a tuple with the InputAudioMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetInputAudioMtokOk() (*float64, bool) {
	if o == nil || o.InputAudioMtok == nil {
		return nil, false
	}
	return o.InputAudioMtok, true
}

// HasInputAudioMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasInputAudioMtok() bool {
	return o != nil && o.InputAudioMtok != nil
}

// SetInputAudioMtok gets a reference to the given float64 and assigns it to the InputAudioMtok field.
func (o *LLMObsCustomPricingTier) SetInputAudioMtok(v float64) {
	o.InputAudioMtok = &v
}

// GetInputImageMtok returns the InputImageMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetInputImageMtok() float64 {
	if o == nil || o.InputImageMtok == nil {
		var ret float64
		return ret
	}
	return *o.InputImageMtok
}

// GetInputImageMtokOk returns a tuple with the InputImageMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetInputImageMtokOk() (*float64, bool) {
	if o == nil || o.InputImageMtok == nil {
		return nil, false
	}
	return o.InputImageMtok, true
}

// HasInputImageMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasInputImageMtok() bool {
	return o != nil && o.InputImageMtok != nil
}

// SetInputImageMtok gets a reference to the given float64 and assigns it to the InputImageMtok field.
func (o *LLMObsCustomPricingTier) SetInputImageMtok(v float64) {
	o.InputImageMtok = &v
}

// GetMinInputTokens returns the MinInputTokens field value.
func (o *LLMObsCustomPricingTier) GetMinInputTokens() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MinInputTokens
}

// GetMinInputTokensOk returns a tuple with the MinInputTokens field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetMinInputTokensOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MinInputTokens, true
}

// SetMinInputTokens sets field value.
func (o *LLMObsCustomPricingTier) SetMinInputTokens(v int64) {
	o.MinInputTokens = v
}

// GetNonCachedInputMtok returns the NonCachedInputMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetNonCachedInputMtok() float64 {
	if o == nil || o.NonCachedInputMtok == nil {
		var ret float64
		return ret
	}
	return *o.NonCachedInputMtok
}

// GetNonCachedInputMtokOk returns a tuple with the NonCachedInputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetNonCachedInputMtokOk() (*float64, bool) {
	if o == nil || o.NonCachedInputMtok == nil {
		return nil, false
	}
	return o.NonCachedInputMtok, true
}

// HasNonCachedInputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasNonCachedInputMtok() bool {
	return o != nil && o.NonCachedInputMtok != nil
}

// SetNonCachedInputMtok gets a reference to the given float64 and assigns it to the NonCachedInputMtok field.
func (o *LLMObsCustomPricingTier) SetNonCachedInputMtok(v float64) {
	o.NonCachedInputMtok = &v
}

// GetOutputAudioMtok returns the OutputAudioMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetOutputAudioMtok() float64 {
	if o == nil || o.OutputAudioMtok == nil {
		var ret float64
		return ret
	}
	return *o.OutputAudioMtok
}

// GetOutputAudioMtokOk returns a tuple with the OutputAudioMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetOutputAudioMtokOk() (*float64, bool) {
	if o == nil || o.OutputAudioMtok == nil {
		return nil, false
	}
	return o.OutputAudioMtok, true
}

// HasOutputAudioMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasOutputAudioMtok() bool {
	return o != nil && o.OutputAudioMtok != nil
}

// SetOutputAudioMtok gets a reference to the given float64 and assigns it to the OutputAudioMtok field.
func (o *LLMObsCustomPricingTier) SetOutputAudioMtok(v float64) {
	o.OutputAudioMtok = &v
}

// GetOutputImageMtok returns the OutputImageMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetOutputImageMtok() float64 {
	if o == nil || o.OutputImageMtok == nil {
		var ret float64
		return ret
	}
	return *o.OutputImageMtok
}

// GetOutputImageMtokOk returns a tuple with the OutputImageMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetOutputImageMtokOk() (*float64, bool) {
	if o == nil || o.OutputImageMtok == nil {
		return nil, false
	}
	return o.OutputImageMtok, true
}

// HasOutputImageMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasOutputImageMtok() bool {
	return o != nil && o.OutputImageMtok != nil
}

// SetOutputImageMtok gets a reference to the given float64 and assigns it to the OutputImageMtok field.
func (o *LLMObsCustomPricingTier) SetOutputImageMtok(v float64) {
	o.OutputImageMtok = &v
}

// GetOutputMtok returns the OutputMtok field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetOutputMtok() float64 {
	if o == nil || o.OutputMtok == nil {
		var ret float64
		return ret
	}
	return *o.OutputMtok
}

// GetOutputMtokOk returns a tuple with the OutputMtok field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetOutputMtokOk() (*float64, bool) {
	if o == nil || o.OutputMtok == nil {
		return nil, false
	}
	return o.OutputMtok, true
}

// HasOutputMtok returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasOutputMtok() bool {
	return o != nil && o.OutputMtok != nil
}

// SetOutputMtok gets a reference to the given float64 and assigns it to the OutputMtok field.
func (o *LLMObsCustomPricingTier) SetOutputMtok(v float64) {
	o.OutputMtok = &v
}

// GetStorageSearchKcall returns the StorageSearchKcall field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetStorageSearchKcall() float64 {
	if o == nil || o.StorageSearchKcall == nil {
		var ret float64
		return ret
	}
	return *o.StorageSearchKcall
}

// GetStorageSearchKcallOk returns a tuple with the StorageSearchKcall field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetStorageSearchKcallOk() (*float64, bool) {
	if o == nil || o.StorageSearchKcall == nil {
		return nil, false
	}
	return o.StorageSearchKcall, true
}

// HasStorageSearchKcall returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasStorageSearchKcall() bool {
	return o != nil && o.StorageSearchKcall != nil
}

// SetStorageSearchKcall gets a reference to the given float64 and assigns it to the StorageSearchKcall field.
func (o *LLMObsCustomPricingTier) SetStorageSearchKcall(v float64) {
	o.StorageSearchKcall = &v
}

// GetWebSearchKcall returns the WebSearchKcall field value if set, zero value otherwise.
func (o *LLMObsCustomPricingTier) GetWebSearchKcall() float64 {
	if o == nil || o.WebSearchKcall == nil {
		var ret float64
		return ret
	}
	return *o.WebSearchKcall
}

// GetWebSearchKcallOk returns a tuple with the WebSearchKcall field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingTier) GetWebSearchKcallOk() (*float64, bool) {
	if o == nil || o.WebSearchKcall == nil {
		return nil, false
	}
	return o.WebSearchKcall, true
}

// HasWebSearchKcall returns a boolean if a field has been set.
func (o *LLMObsCustomPricingTier) HasWebSearchKcall() bool {
	return o != nil && o.WebSearchKcall != nil
}

// SetWebSearchKcall gets a reference to the given float64 and assigns it to the WebSearchKcall field.
func (o *LLMObsCustomPricingTier) SetWebSearchKcall(v float64) {
	o.WebSearchKcall = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingTier) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CacheAudioReadMtok != nil {
		toSerialize["cache_audio_read_mtok"] = o.CacheAudioReadMtok
	}
	if o.CacheImageReadMtok != nil {
		toSerialize["cache_image_read_mtok"] = o.CacheImageReadMtok
	}
	if o.CacheReadInputMtok != nil {
		toSerialize["cache_read_input_mtok"] = o.CacheReadInputMtok
	}
	if o.CacheWriteMtok != nil {
		toSerialize["cache_write_mtok"] = o.CacheWriteMtok
	}
	if o.InputAudioMtok != nil {
		toSerialize["input_audio_mtok"] = o.InputAudioMtok
	}
	if o.InputImageMtok != nil {
		toSerialize["input_image_mtok"] = o.InputImageMtok
	}
	toSerialize["min_input_tokens"] = o.MinInputTokens
	if o.NonCachedInputMtok != nil {
		toSerialize["non_cached_input_mtok"] = o.NonCachedInputMtok
	}
	if o.OutputAudioMtok != nil {
		toSerialize["output_audio_mtok"] = o.OutputAudioMtok
	}
	if o.OutputImageMtok != nil {
		toSerialize["output_image_mtok"] = o.OutputImageMtok
	}
	if o.OutputMtok != nil {
		toSerialize["output_mtok"] = o.OutputMtok
	}
	if o.StorageSearchKcall != nil {
		toSerialize["storage_search_kcall"] = o.StorageSearchKcall
	}
	if o.WebSearchKcall != nil {
		toSerialize["web_search_kcall"] = o.WebSearchKcall
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingTier) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CacheAudioReadMtok *float64 `json:"cache_audio_read_mtok,omitempty"`
		CacheImageReadMtok *float64 `json:"cache_image_read_mtok,omitempty"`
		CacheReadInputMtok *float64 `json:"cache_read_input_mtok,omitempty"`
		CacheWriteMtok     *float64 `json:"cache_write_mtok,omitempty"`
		InputAudioMtok     *float64 `json:"input_audio_mtok,omitempty"`
		InputImageMtok     *float64 `json:"input_image_mtok,omitempty"`
		MinInputTokens     *int64   `json:"min_input_tokens"`
		NonCachedInputMtok *float64 `json:"non_cached_input_mtok,omitempty"`
		OutputAudioMtok    *float64 `json:"output_audio_mtok,omitempty"`
		OutputImageMtok    *float64 `json:"output_image_mtok,omitempty"`
		OutputMtok         *float64 `json:"output_mtok,omitempty"`
		StorageSearchKcall *float64 `json:"storage_search_kcall,omitempty"`
		WebSearchKcall     *float64 `json:"web_search_kcall,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.MinInputTokens == nil {
		return fmt.Errorf("required field min_input_tokens missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cache_audio_read_mtok", "cache_image_read_mtok", "cache_read_input_mtok", "cache_write_mtok", "input_audio_mtok", "input_image_mtok", "min_input_tokens", "non_cached_input_mtok", "output_audio_mtok", "output_image_mtok", "output_mtok", "storage_search_kcall", "web_search_kcall"})
	} else {
		return err
	}
	o.CacheAudioReadMtok = all.CacheAudioReadMtok
	o.CacheImageReadMtok = all.CacheImageReadMtok
	o.CacheReadInputMtok = all.CacheReadInputMtok
	o.CacheWriteMtok = all.CacheWriteMtok
	o.InputAudioMtok = all.InputAudioMtok
	o.InputImageMtok = all.InputImageMtok
	o.MinInputTokens = *all.MinInputTokens
	o.NonCachedInputMtok = all.NonCachedInputMtok
	o.OutputAudioMtok = all.OutputAudioMtok
	o.OutputImageMtok = all.OutputImageMtok
	o.OutputMtok = all.OutputMtok
	o.StorageSearchKcall = all.StorageSearchKcall
	o.WebSearchKcall = all.WebSearchKcall

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
