// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LLMObsCustomPricingCatalogMeta Pagination metadata of a catalog search.
type LLMObsCustomPricingCatalogMeta struct {
	// Cursor for the next page. Pass it as `page[cursor]` to get the next page.
	// Empty on the last page.
	After string `json:"after"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsCustomPricingCatalogMeta instantiates a new LLMObsCustomPricingCatalogMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsCustomPricingCatalogMeta(after string) *LLMObsCustomPricingCatalogMeta {
	this := LLMObsCustomPricingCatalogMeta{}
	this.After = after
	return &this
}

// NewLLMObsCustomPricingCatalogMetaWithDefaults instantiates a new LLMObsCustomPricingCatalogMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsCustomPricingCatalogMetaWithDefaults() *LLMObsCustomPricingCatalogMeta {
	this := LLMObsCustomPricingCatalogMeta{}
	return &this
}

// GetAfter returns the After field value.
func (o *LLMObsCustomPricingCatalogMeta) GetAfter() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.After
}

// GetAfterOk returns a tuple with the After field value
// and a boolean to check if the value has been set.
func (o *LLMObsCustomPricingCatalogMeta) GetAfterOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.After, true
}

// SetAfter sets field value.
func (o *LLMObsCustomPricingCatalogMeta) SetAfter(v string) {
	o.After = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsCustomPricingCatalogMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["after"] = o.After

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsCustomPricingCatalogMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		After *string `json:"after"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.After == nil {
		return fmt.Errorf("required field after missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"after"})
	} else {
		return err
	}
	o.After = *all.After

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
