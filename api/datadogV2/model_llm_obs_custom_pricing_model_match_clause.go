// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingModelMatchClause A single model name condition. Set exactly one of `equals`, `starts_with`, `ends_with`,
// or `contains` to a non-empty string.
type LLMObsCustomPricingModelMatchClause struct {
	// Matches model names that contain this string.
	Contains *string `json:"contains,omitempty"`
	// Matches model names that end with this string.
	EndsWith *string `json:"ends_with,omitempty"`
	// Matches model names equal to this string.
	Equals *string `json:"equals,omitempty"`
	// Matches model names that start with this string.
	StartsWith *string `json:"starts_with,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingModelMatchClause instantiates a new LLMObsCustomPricingModelMatchClause object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingModelMatchClause() *LLMObsCustomPricingModelMatchClause {
	this := LLMObsCustomPricingModelMatchClause{}
	return &this
}

// NewLLMObsCustomPricingModelMatchClauseWithDefaults instantiates a new LLMObsCustomPricingModelMatchClause object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingModelMatchClauseWithDefaults() *LLMObsCustomPricingModelMatchClause {
	this := LLMObsCustomPricingModelMatchClause{}
	return &this
}

// GetContains returns the Contains field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatchClause) GetContains() string {
	if o == nil || o.Contains == nil {
		var ret string
		return ret
	}
	return *o.Contains
}

// GetContainsOk returns a tuple with the Contains field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatchClause) GetContainsOk() (*string, bool) {
	if o == nil || o.Contains == nil {
		return nil, false
	}
	return o.Contains, true
}

// HasContains returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatchClause) HasContains() bool {
	return o != nil && o.Contains != nil
}

// SetContains gets a reference to the given string and assigns it to the Contains field.
func (o *LLMObsCustomPricingModelMatchClause) SetContains(v string) {
	o.Contains = &v
}

// GetEndsWith returns the EndsWith field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatchClause) GetEndsWith() string {
	if o == nil || o.EndsWith == nil {
		var ret string
		return ret
	}
	return *o.EndsWith
}

// GetEndsWithOk returns a tuple with the EndsWith field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatchClause) GetEndsWithOk() (*string, bool) {
	if o == nil || o.EndsWith == nil {
		return nil, false
	}
	return o.EndsWith, true
}

// HasEndsWith returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatchClause) HasEndsWith() bool {
	return o != nil && o.EndsWith != nil
}

// SetEndsWith gets a reference to the given string and assigns it to the EndsWith field.
func (o *LLMObsCustomPricingModelMatchClause) SetEndsWith(v string) {
	o.EndsWith = &v
}

// GetEquals returns the Equals field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatchClause) GetEquals() string {
	if o == nil || o.Equals == nil {
		var ret string
		return ret
	}
	return *o.Equals
}

// GetEqualsOk returns a tuple with the Equals field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatchClause) GetEqualsOk() (*string, bool) {
	if o == nil || o.Equals == nil {
		return nil, false
	}
	return o.Equals, true
}

// HasEquals returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatchClause) HasEquals() bool {
	return o != nil && o.Equals != nil
}

// SetEquals gets a reference to the given string and assigns it to the Equals field.
func (o *LLMObsCustomPricingModelMatchClause) SetEquals(v string) {
	o.Equals = &v
}

// GetStartsWith returns the StartsWith field value if set, zero value otherwise.
func (o *LLMObsCustomPricingModelMatchClause) GetStartsWith() string {
	if o == nil || o.StartsWith == nil {
		var ret string
		return ret
	}
	return *o.StartsWith
}

// GetStartsWithOk returns a tuple with the StartsWith field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingModelMatchClause) GetStartsWithOk() (*string, bool) {
	if o == nil || o.StartsWith == nil {
		return nil, false
	}
	return o.StartsWith, true
}

// HasStartsWith returns a boolean if a field has been set.
func (o *LLMObsCustomPricingModelMatchClause) HasStartsWith() bool {
	return o != nil && o.StartsWith != nil
}

// SetStartsWith gets a reference to the given string and assigns it to the StartsWith field.
func (o *LLMObsCustomPricingModelMatchClause) SetStartsWith(v string) {
	o.StartsWith = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingModelMatchClause) MarshalJSON() ([]byte, error) {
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
	if o.StartsWith != nil {
		toSerialize["starts_with"] = o.StartsWith
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingModelMatchClause) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Contains   *string `json:"contains,omitempty"`
		EndsWith   *string `json:"ends_with,omitempty"`
		Equals     *string `json:"equals,omitempty"`
		StartsWith *string `json:"starts_with,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"contains", "ends_with", "equals", "starts_with"})
	} else {
		return err
	}
	o.Contains = all.Contains
	o.EndsWith = all.EndsWith
	o.Equals = all.Equals
	o.StartsWith = all.StartsWith

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
