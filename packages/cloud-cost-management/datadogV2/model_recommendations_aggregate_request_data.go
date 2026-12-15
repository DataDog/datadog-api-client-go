// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateRequestData JSON:API resource for a cost recommendations aggregate request.
type RecommendationsAggregateRequestData struct {
	// The recommendations to aggregate, and what to compute over them.
	Attributes RecommendationsAggregateRequestAttributes `json:"attributes"`
	// Cost recommendations aggregate request resource type.
	Type RecommendationsAggregateRequestDataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateRequestData instantiates a new RecommendationsAggregateRequestData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateRequestData(attributes RecommendationsAggregateRequestAttributes, typeVar RecommendationsAggregateRequestDataType) *RecommendationsAggregateRequestData {
	this := RecommendationsAggregateRequestData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewRecommendationsAggregateRequestDataWithDefaults instantiates a new RecommendationsAggregateRequestData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateRequestDataWithDefaults() *RecommendationsAggregateRequestData {
	this := RecommendationsAggregateRequestData{}
	var typeVar RecommendationsAggregateRequestDataType = RECOMMENDATIONSAGGREGATEREQUESTDATATYPE_RECOMMENDATIONS_AGGREGATE_REQUEST
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *RecommendationsAggregateRequestData) GetAttributes() RecommendationsAggregateRequestAttributes {
	if o == nil {
		var ret RecommendationsAggregateRequestAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestData) GetAttributesOk() (*RecommendationsAggregateRequestAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *RecommendationsAggregateRequestData) SetAttributes(v RecommendationsAggregateRequestAttributes) {
	o.Attributes = v
}

// GetType returns the Type field value.
func (o *RecommendationsAggregateRequestData) GetType() RecommendationsAggregateRequestDataType {
	if o == nil {
		var ret RecommendationsAggregateRequestDataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestData) GetTypeOk() (*RecommendationsAggregateRequestDataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RecommendationsAggregateRequestData) SetType(v RecommendationsAggregateRequestDataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateRequestData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateRequestData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *RecommendationsAggregateRequestAttributes `json:"attributes"`
		Type       *RecommendationsAggregateRequestDataType   `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
