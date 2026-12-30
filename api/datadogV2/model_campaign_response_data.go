// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CampaignResponseData Campaign data.
type CampaignResponseData struct {
	// Campaign attributes.
	Attributes CampaignResponseAttributes `json:"attributes"`
	// The unique ID of the campaign.
	Id string `json:"id"`
	// Counts for the campaign, returned with `include_meta=true`. Counts can lag a few minutes behind a change to the campaign or its rules.
	Meta *CampaignMeta `json:"meta,omitempty"`
	// Resources related to a campaign.
	Relationships *CampaignRelationships `json:"relationships,omitempty"`
	// The JSON:API type for campaigns.
	Type CampaignType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCampaignResponseData instantiates a new CampaignResponseData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCampaignResponseData(attributes CampaignResponseAttributes, id string, typeVar CampaignType) *CampaignResponseData {
	this := CampaignResponseData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewCampaignResponseDataWithDefaults instantiates a new CampaignResponseData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCampaignResponseDataWithDefaults() *CampaignResponseData {
	this := CampaignResponseData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *CampaignResponseData) GetAttributes() CampaignResponseAttributes {
	if o == nil {
		var ret CampaignResponseAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *CampaignResponseData) GetAttributesOk() (*CampaignResponseAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *CampaignResponseData) SetAttributes(v CampaignResponseAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *CampaignResponseData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *CampaignResponseData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *CampaignResponseData) SetId(v string) {
	o.Id = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *CampaignResponseData) GetMeta() CampaignMeta {
	if o == nil || o.Meta == nil {
		var ret CampaignMeta
		return ret
	}
	return *o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignResponseData) GetMetaOk() (*CampaignMeta, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *CampaignResponseData) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given CampaignMeta and assigns it to the Meta field.
func (o *CampaignResponseData) SetMeta(v CampaignMeta) {
	o.Meta = &v
}

// GetRelationships returns the Relationships field value if set, zero value otherwise.
func (o *CampaignResponseData) GetRelationships() CampaignRelationships {
	if o == nil || o.Relationships == nil {
		var ret CampaignRelationships
		return ret
	}
	return *o.Relationships
}

// GetRelationshipsOk returns a tuple with the Relationships field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignResponseData) GetRelationshipsOk() (*CampaignRelationships, bool) {
	if o == nil || o.Relationships == nil {
		return nil, false
	}
	return o.Relationships, true
}

// HasRelationships returns a boolean if a field has been set.
func (o *CampaignResponseData) HasRelationships() bool {
	return o != nil && o.Relationships != nil
}

// SetRelationships gets a reference to the given CampaignRelationships and assigns it to the Relationships field.
func (o *CampaignResponseData) SetRelationships(v CampaignRelationships) {
	o.Relationships = &v
}

// GetType returns the Type field value.
func (o *CampaignResponseData) GetType() CampaignType {
	if o == nil {
		var ret CampaignType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *CampaignResponseData) GetTypeOk() (*CampaignType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *CampaignResponseData) SetType(v CampaignType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CampaignResponseData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	if o.Meta != nil {
		toSerialize["meta"] = o.Meta
	}
	if o.Relationships != nil {
		toSerialize["relationships"] = o.Relationships
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CampaignResponseData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes    *CampaignResponseAttributes `json:"attributes"`
		Id            *string                     `json:"id"`
		Meta          *CampaignMeta               `json:"meta,omitempty"`
		Relationships *CampaignRelationships      `json:"relationships,omitempty"`
		Type          *CampaignType               `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "meta", "relationships", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = *all.Id
	if all.Meta != nil && all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = all.Meta
	if all.Relationships != nil && all.Relationships.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Relationships = all.Relationships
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
