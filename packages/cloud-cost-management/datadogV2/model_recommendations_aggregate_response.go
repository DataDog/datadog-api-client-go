// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateResponse Aggregated cost recommendations.
type RecommendationsAggregateResponse struct {
	// JSON:API resource holding the aggregation results.
	Data RecommendationsAggregateResponseData `json:"data"`
	// Metadata about the aggregation.
	Meta RecommendationsAggregateResponseMeta `json:"meta"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateResponse instantiates a new RecommendationsAggregateResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateResponse(data RecommendationsAggregateResponseData, meta RecommendationsAggregateResponseMeta) *RecommendationsAggregateResponse {
	this := RecommendationsAggregateResponse{}
	this.Data = data
	this.Meta = meta
	return &this
}

// NewRecommendationsAggregateResponseWithDefaults instantiates a new RecommendationsAggregateResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateResponseWithDefaults() *RecommendationsAggregateResponse {
	this := RecommendationsAggregateResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *RecommendationsAggregateResponse) GetData() RecommendationsAggregateResponseData {
	if o == nil {
		var ret RecommendationsAggregateResponseData
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponse) GetDataOk() (*RecommendationsAggregateResponseData, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *RecommendationsAggregateResponse) SetData(v RecommendationsAggregateResponseData) {
	o.Data = v
}

// GetMeta returns the Meta field value.
func (o *RecommendationsAggregateResponse) GetMeta() RecommendationsAggregateResponseMeta {
	if o == nil {
		var ret RecommendationsAggregateResponseMeta
		return ret
	}
	return o.Meta
}

// GetMetaOk returns a tuple with the Meta field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponse) GetMetaOk() (*RecommendationsAggregateResponseMeta, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Meta, true
}

// SetMeta sets field value.
func (o *RecommendationsAggregateResponse) SetMeta(v RecommendationsAggregateResponseMeta) {
	o.Meta = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	toSerialize["meta"] = o.Meta

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *RecommendationsAggregateResponseData `json:"data"`
		Meta *RecommendationsAggregateResponseMeta `json:"meta"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	if all.Meta == nil {
		return fmt.Errorf("required field meta missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "meta"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Data.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Data = *all.Data
	if all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = *all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
