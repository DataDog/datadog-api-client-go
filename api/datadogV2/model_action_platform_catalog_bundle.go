// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformCatalogBundle Action bundle resource.
type ActionPlatformCatalogBundle struct {
	// Action bundle attributes. Property names use camel case.
	Attributes ActionPlatformCatalogBundleAttributes `json:"attributes"`
	// Resource identifier.
	Id string `json:"id"`
	// Resource metadata.
	Meta map[string]interface{} `json:"meta,omitempty"`
	// Related resource identifiers.
	Relationships map[string]interface{} `json:"relationships,omitempty"`
	// Bundle resource type returned by the catalog API.
	Type ActionPlatformCatalogBundleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformCatalogBundle instantiates a new ActionPlatformCatalogBundle object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformCatalogBundle(attributes ActionPlatformCatalogBundleAttributes, id string, typeVar ActionPlatformCatalogBundleType) *ActionPlatformCatalogBundle {
	this := ActionPlatformCatalogBundle{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewActionPlatformCatalogBundleWithDefaults instantiates a new ActionPlatformCatalogBundle object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformCatalogBundleWithDefaults() *ActionPlatformCatalogBundle {
	this := ActionPlatformCatalogBundle{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *ActionPlatformCatalogBundle) GetAttributes() ActionPlatformCatalogBundleAttributes {
	if o == nil {
		var ret ActionPlatformCatalogBundleAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundle) GetAttributesOk() (*ActionPlatformCatalogBundleAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *ActionPlatformCatalogBundle) SetAttributes(v ActionPlatformCatalogBundleAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *ActionPlatformCatalogBundle) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundle) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ActionPlatformCatalogBundle) SetId(v string) {
	o.Id = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundle) GetMeta() map[string]interface{} {
	if o == nil || o.Meta == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundle) GetMetaOk() (*map[string]interface{}, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return &o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundle) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given map[string]interface{} and assigns it to the Meta field.
func (o *ActionPlatformCatalogBundle) SetMeta(v map[string]interface{}) {
	o.Meta = v
}

// GetRelationships returns the Relationships field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundle) GetRelationships() map[string]interface{} {
	if o == nil || o.Relationships == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Relationships
}

// GetRelationshipsOk returns a tuple with the Relationships field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundle) GetRelationshipsOk() (*map[string]interface{}, bool) {
	if o == nil || o.Relationships == nil {
		return nil, false
	}
	return &o.Relationships, true
}

// HasRelationships returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundle) HasRelationships() bool {
	return o != nil && o.Relationships != nil
}

// SetRelationships gets a reference to the given map[string]interface{} and assigns it to the Relationships field.
func (o *ActionPlatformCatalogBundle) SetRelationships(v map[string]interface{}) {
	o.Relationships = v
}

// GetType returns the Type field value.
func (o *ActionPlatformCatalogBundle) GetType() ActionPlatformCatalogBundleType {
	if o == nil {
		var ret ActionPlatformCatalogBundleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundle) GetTypeOk() (*ActionPlatformCatalogBundleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ActionPlatformCatalogBundle) SetType(v ActionPlatformCatalogBundleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformCatalogBundle) MarshalJSON() ([]byte, error) {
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
func (o *ActionPlatformCatalogBundle) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes    *ActionPlatformCatalogBundleAttributes `json:"attributes"`
		Id            *string                                `json:"id"`
		Meta          map[string]interface{}                 `json:"meta,omitempty"`
		Relationships map[string]interface{}                 `json:"relationships,omitempty"`
		Type          *ActionPlatformCatalogBundleType       `json:"type"`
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
	o.Meta = all.Meta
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
