// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingModelMatch Additional model names that a `custom_model` rule applies to. Set exactly one key:
// `equals`, `starts_with`, `ends_with`, or `contains` with a non-empty string, or `or`
// with a flat list of those conditions. Regular expressions, `and`, and nested `or`
// are not supported. The compact JSON must be at most 1 KiB.
// Only allowed on `custom_model` rules.
type LLMObsCustomPricingModelMatch struct {
	// Matches model names that contain this string.
	Contains *string `json:"contains,omitempty"`
	// Matches model names that end with this string.
	EndsWith *string `json:"ends_with,omitempty"`
	// Matches model names equal to this string.
	Equals *string `json:"equals,omitempty"`
	// A list of model name conditions, any one of which matches.
	Or []LLMObsCustomPricingModelMatchClause `json:"or,omitempty"`
	// Matches model names that start with this string.
	StartsWith *string `json:"starts_with,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingModelMatch instantiates a new LLMObsCustomPricingModelMatch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingModelMatch() *LLMObsCustomPricingModelMatch {
	this := LLMObsCustomPricingModelMatch{}
	return &this
}

// NewLLMObsCustomPricingModelMatchWithDefaults instantiates a new LLMObsCustomPricingModelMatch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingModelMatchWithDefaults() *LLMObsCustomPricingModelMatch {
	this := LLMObsCustomPricingModelMatch{}
	return &this
}

// GetContains returns the Contains field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatch) GetContains() string {
	if o == nil || o.Contains == nil {
		var ret string
		return ret
	}
	return *o.Contains
}

// GetContainsOk returns a tuple with the Contains field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatch) GetContainsOk() (*string, bool) {
	if o == nil || o.Contains == nil {
		return nil, false
	}
	return o.Contains, true
}

// HasContains returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatch) HasContains() bool {
	return o != nil && o.Contains != nil
}

// SetContains gets a reference to the given string and assigns it to the Contains field.
func (o *LLMObsCustomPricingModelMatch) SetContains(v string) {
	o.Contains = &v
}

// GetEndsWith returns the EndsWith field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatch) GetEndsWith() string {
	if o == nil || o.EndsWith == nil {
		var ret string
		return ret
	}
	return *o.EndsWith
}

// GetEndsWithOk returns a tuple with the EndsWith field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatch) GetEndsWithOk() (*string, bool) {
	if o == nil || o.EndsWith == nil {
		return nil, false
	}
	return o.EndsWith, true
}

// HasEndsWith returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatch) HasEndsWith() bool {
	return o != nil && o.EndsWith != nil
}

// SetEndsWith gets a reference to the given string and assigns it to the EndsWith field.
func (o *LLMObsCustomPricingModelMatch) SetEndsWith(v string) {
	o.EndsWith = &v
}

// GetEquals returns the Equals field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatch) GetEquals() string {
	if o == nil || o.Equals == nil {
		var ret string
		return ret
	}
	return *o.Equals
}

// GetEqualsOk returns a tuple with the Equals field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatch) GetEqualsOk() (*string, bool) {
	if o == nil || o.Equals == nil {
		return nil, false
	}
	return o.Equals, true
}

// HasEquals returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatch) HasEquals() bool {
	return o != nil && o.Equals != nil
}

// SetEquals gets a reference to the given string and assigns it to the Equals field.
func (o *LLMObsCustomPricingModelMatch) SetEquals(v string) {
	o.Equals = &v
}

// GetOr returns the Or field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatch) GetOr() []LLMObsCustomPricingModelMatchClause {
	if o == nil || o.Or == nil {
		var ret []LLMObsCustomPricingModelMatchClause
		return ret
	}
	return o.Or
}

// GetOrOk returns a tuple with the Or field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatch) GetOrOk() (*[]LLMObsCustomPricingModelMatchClause, bool) {
	if o == nil || o.Or == nil {
		return nil, false
	}
	return &o.Or, true
}

// HasOr returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatch) HasOr() bool {
	return o != nil && o.Or != nil
}

// SetOr gets a reference to the given []LLMObsCustomPricingModelMatchClause and assigns it to the Or field.
func (o *LLMObsCustomPricingModelMatch) SetOr(v []LLMObsCustomPricingModelMatchClause) {
	o.Or = v
}

// GetStartsWith returns the StartsWith field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatch) GetStartsWith() string {
	if o == nil || o.StartsWith == nil {
		var ret string
		return ret
	}
	return *o.StartsWith
}

// GetStartsWithOk returns a tuple with the StartsWith field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatch) GetStartsWithOk() (*string, bool) {
	if o == nil || o.StartsWith == nil {
		return nil, false
	}
	return o.StartsWith, true
}

// HasStartsWith returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatch) HasStartsWith() bool {
	return o != nil && o.StartsWith != nil
}

// SetStartsWith gets a reference to the given string and assigns it to the StartsWith field.
func (o *LLMObsCustomPricingModelMatch) SetStartsWith(v string) {
	o.StartsWith = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingModelMatch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Contains != nil {
		toSerialize["contains"] = o.Contains
	}
	if o.EndsWith != nil {
		toSerialize["ends_with"] = o.EndsWith
	}
	if o.Equals != nil {
		toSerialize["equals"] = o.Equals
	}
	if o.Or != nil {
		toSerialize["or"] = o.Or
	}
	if o.StartsWith != nil {
		toSerialize["starts_with"] = o.StartsWith
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingModelMatch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Contains   *string                               `json:"contains,omitempty"`
		EndsWith   *string                               `json:"ends_with,omitempty"`
		Equals     *string                               `json:"equals,omitempty"`
		Or         []LLMObsCustomPricingModelMatchClause `json:"or,omitempty"`
		StartsWith *string                               `json:"starts_with,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"contains", "ends_with", "equals", "or", "starts_with"})
	} else {
		return err
	}
	o.Contains = all.Contains
	o.EndsWith = all.EndsWith
	o.Equals = all.Equals
	o.Or = all.Or
	o.StartsWith = all.StartsWith

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}

// NullableLLMObsCustomPricingModelMatch handles when a null is used for LLMObsCustomPricingModelMatch.
type NullableLLMObsCustomPricingModelMatch struct {
	value *LLMObsCustomPricingModelMatch
	isSet bool
}

// Get returns the associated value.
func (v NullableLLMObsCustomPricingModelMatch) Get() *LLMObsCustomPricingModelMatch {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableLLMObsCustomPricingModelMatch) Set(val *LLMObsCustomPricingModelMatch) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableLLMObsCustomPricingModelMatch) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableLLMObsCustomPricingModelMatch) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableLLMObsCustomPricingModelMatch initializes the struct as if Set has been called.
func NewNullableLLMObsCustomPricingModelMatch(val *LLMObsCustomPricingModelMatch) *NullableLLMObsCustomPricingModelMatch {
	return &NullableLLMObsCustomPricingModelMatch{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableLLMObsCustomPricingModelMatch) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableLLMObsCustomPricingModelMatch) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
