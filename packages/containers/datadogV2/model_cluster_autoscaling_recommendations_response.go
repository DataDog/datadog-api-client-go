// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationsResponse The latest periodic cluster autoscaling recommendations.
type ClusterAutoscalingRecommendationsResponse struct {
	// One recommendation for each included node pool.
	Data []ClusterAutoscalingRecommendationData `json:"data"`
	// Metadata shared by all recommendations in the response.
	Meta *ClusterAutoscalingRecommendationsMeta `json:"meta,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationsResponse instantiates a new ClusterAutoscalingRecommendationsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationsResponse(data []ClusterAutoscalingRecommendationData) *ClusterAutoscalingRecommendationsResponse {
	this := ClusterAutoscalingRecommendationsResponse{}
	this.Data = data
	return &this
}

// NewClusterAutoscalingRecommendationsResponseWithDefaults instantiates a new ClusterAutoscalingRecommendationsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationsResponseWithDefaults() *ClusterAutoscalingRecommendationsResponse {
	this := ClusterAutoscalingRecommendationsResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *ClusterAutoscalingRecommendationsResponse) GetData() []ClusterAutoscalingRecommendationData {
	if o == nil {
		var ret []ClusterAutoscalingRecommendationData
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationsResponse) GetDataOk() (*[]ClusterAutoscalingRecommendationData, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *ClusterAutoscalingRecommendationsResponse) SetData(v []ClusterAutoscalingRecommendationData) {
	o.Data = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *ClusterAutoscalingRecommendationsResponse) GetMeta() ClusterAutoscalingRecommendationsMeta {
	if o == nil || o.Meta == nil {
		var ret ClusterAutoscalingRecommendationsMeta
		return ret
	}
	return *o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationsResponse) GetMetaOk() (*ClusterAutoscalingRecommendationsMeta, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *ClusterAutoscalingRecommendationsResponse) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given ClusterAutoscalingRecommendationsMeta and assigns it to the Meta field.
func (o *ClusterAutoscalingRecommendationsResponse) SetMeta(v ClusterAutoscalingRecommendationsMeta) {
	o.Meta = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationsResponse) MarshalJSON() ([]byte, error) {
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
func (o *ClusterAutoscalingRecommendationsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *[]ClusterAutoscalingRecommendationData `json:"data"`
		Meta *ClusterAutoscalingRecommendationsMeta  `json:"meta,omitempty"`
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
