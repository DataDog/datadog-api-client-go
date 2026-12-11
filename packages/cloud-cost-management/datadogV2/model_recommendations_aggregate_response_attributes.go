// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateResponseAttributes The aggregation results.
type RecommendationsAggregateResponseAttributes struct {
	// The buckets, ordered by the first `group_by` field, then by each following field within it. Empty
	// when no recommendation matched.
	Buckets []RecommendationsAggregateBucket `json:"buckets"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateResponseAttributes instantiates a new RecommendationsAggregateResponseAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateResponseAttributes(buckets []RecommendationsAggregateBucket) *RecommendationsAggregateResponseAttributes {
	this := RecommendationsAggregateResponseAttributes{}
	this.Buckets = buckets
	return &this
}

// NewRecommendationsAggregateResponseAttributesWithDefaults instantiates a new RecommendationsAggregateResponseAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateResponseAttributesWithDefaults() *RecommendationsAggregateResponseAttributes {
	this := RecommendationsAggregateResponseAttributes{}
	return &this
}

// GetBuckets returns the Buckets field value.
func (o *RecommendationsAggregateResponseAttributes) GetBuckets() []RecommendationsAggregateBucket {
	if o == nil {
		var ret []RecommendationsAggregateBucket
		return ret
	}
	return o.Buckets
}

// GetBucketsOk returns a tuple with the Buckets field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponseAttributes) GetBucketsOk() (*[]RecommendationsAggregateBucket, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Buckets, true
}

// SetBuckets sets field value.
func (o *RecommendationsAggregateResponseAttributes) SetBuckets(v []RecommendationsAggregateBucket) {
	o.Buckets = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateResponseAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["buckets"] = o.Buckets

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateResponseAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Buckets *[]RecommendationsAggregateBucket `json:"buckets"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Buckets == nil {
		return fmt.Errorf("required field buckets missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"buckets"})
	} else {
		return err
	}
	o.Buckets = *all.Buckets

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
