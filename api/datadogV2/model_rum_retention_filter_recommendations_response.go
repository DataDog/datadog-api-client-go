// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterRecommendationsResponse Retention filter recommendations for a RUM application.
type RUMRetentionFilterRecommendationsResponse struct {
	// The recommended retention filters.
	Data []RUMRetentionFilterRecommendation `json:"data"`
	// Metadata about the recommendations in the response.
	Meta *RUMRetentionFilterRecommendationsMeta `json:"meta,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMRetentionFilterRecommendationsResponse instantiates a new RUMRetentionFilterRecommendationsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMRetentionFilterRecommendationsResponse(data []RUMRetentionFilterRecommendation) *RUMRetentionFilterRecommendationsResponse {
	this := RUMRetentionFilterRecommendationsResponse{}
	this.Data = data
	return &this
}

// NewRUMRetentionFilterRecommendationsResponseWithDefaults instantiates a new RUMRetentionFilterRecommendationsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMRetentionFilterRecommendationsResponseWithDefaults() *RUMRetentionFilterRecommendationsResponse {
	this := RUMRetentionFilterRecommendationsResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *RUMRetentionFilterRecommendationsResponse) GetData() []RUMRetentionFilterRecommendation {
	if o == nil {
		var ret []RUMRetentionFilterRecommendation
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterRecommendationsResponse) GetDataOk() (*[]RUMRetentionFilterRecommendation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *RUMRetentionFilterRecommendationsResponse) SetData(v []RUMRetentionFilterRecommendation) {
	o.Data = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *RUMRetentionFilterRecommendationsResponse) GetMeta() RUMRetentionFilterRecommendationsMeta {
	if o == nil || o.Meta == nil {
		var ret RUMRetentionFilterRecommendationsMeta
		return ret
	}
	return *o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterRecommendationsResponse) GetMetaOk() (*RUMRetentionFilterRecommendationsMeta, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *RUMRetentionFilterRecommendationsResponse) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given RUMRetentionFilterRecommendationsMeta and assigns it to the Meta field.
func (o *RUMRetentionFilterRecommendationsResponse) SetMeta(v RUMRetentionFilterRecommendationsMeta) {
	o.Meta = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMRetentionFilterRecommendationsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	if o.Meta != nil {
		toSerialize["meta"] = o.Meta
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMRetentionFilterRecommendationsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *[]RUMRetentionFilterRecommendation    `json:"data"`
		Meta *RUMRetentionFilterRecommendationsMeta `json:"meta,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "meta"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Data = *all.Data
	if all.Meta != nil && all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
