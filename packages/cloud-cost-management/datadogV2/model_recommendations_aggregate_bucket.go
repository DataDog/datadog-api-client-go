// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateBucket The computes of one group of recommendations.
type RecommendationsAggregateBucket struct {
	// The bucket's value for each `group_by` field, keyed by the `expression` as written in the request.
	By map[string]string `json:"by"`
	// The bucket's value for each compute, keyed by `output`. A compute with no value in the bucket is left
	// out.
	Computes map[string]RecommendationsAggregateBucketValue `json:"computes"`
	// ISO 4217 currency code of the bucket's monetary computes. Present only when the request has a
	// monetary compute. Empty for recommendations recorded without a currency. A `__TOTAL__` bucket
	// has the currency only when the other buckets have exactly one non-empty currency; with more,
	// it has none, and its monetary computes are left out.
	Currency *string `json:"currency,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateBucket instantiates a new RecommendationsAggregateBucket object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateBucket(by map[string]string, computes map[string]RecommendationsAggregateBucketValue) *RecommendationsAggregateBucket {
	this := RecommendationsAggregateBucket{}
	this.By = by
	this.Computes = computes
	return &this
}

// NewRecommendationsAggregateBucketWithDefaults instantiates a new RecommendationsAggregateBucket object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateBucketWithDefaults() *RecommendationsAggregateBucket {
	this := RecommendationsAggregateBucket{}
	return &this
}

// GetBy returns the By field value.
func (o *RecommendationsAggregateBucket) GetBy() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}
	return o.By
}

// GetByOk returns a tuple with the By field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateBucket) GetByOk() (*map[string]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.By, true
}

// SetBy sets field value.
func (o *RecommendationsAggregateBucket) SetBy(v map[string]string) {
	o.By = v
}

// GetComputes returns the Computes field value.
func (o *RecommendationsAggregateBucket) GetComputes() map[string]RecommendationsAggregateBucketValue {
	if o == nil {
		var ret map[string]RecommendationsAggregateBucketValue
		return ret
	}
	return o.Computes
}

// GetComputesOk returns a tuple with the Computes field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateBucket) GetComputesOk() (*map[string]RecommendationsAggregateBucketValue, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Computes, true
}

// SetComputes sets field value.
func (o *RecommendationsAggregateBucket) SetComputes(v map[string]RecommendationsAggregateBucketValue) {
	o.Computes = v
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *RecommendationsAggregateBucket) GetCurrency() string {
	if o == nil || o.Currency == nil {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetCurrencyOk returns a tuple with the Currency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateBucket) GetCurrencyOk() (*string, bool) {
	if o == nil || o.Currency == nil {
		return nil, false
	}
	return o.Currency, true
}

// HasCurrency returns a boolean if a field has been set.
func (o *RecommendationsAggregateBucket) HasCurrency() bool {
	return o != nil && o.Currency != nil
}

// SetCurrency gets a reference to the given string and assigns it to the Currency field.
func (o *RecommendationsAggregateBucket) SetCurrency(v string) {
	o.Currency = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateBucket) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["by"] = o.By
	toSerialize["computes"] = o.Computes
	if o.Currency != nil {
		toSerialize["currency"] = o.Currency
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateBucket) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		By       *map[string]string                              `json:"by"`
		Computes *map[string]RecommendationsAggregateBucketValue `json:"computes"`
		Currency *string                                         `json:"currency,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.By == nil {
		return fmt.Errorf("required field by missing")
	}
	if all.Computes == nil {
		return fmt.Errorf("required field computes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"by", "computes", "currency"})
	} else {
		return err
	}
	o.By = *all.By
	o.Computes = *all.Computes
	o.Currency = all.Currency

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
