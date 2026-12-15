// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AWSCloudAuthIntakeMappingUpdateData AWS intake mapping update data.
type AWSCloudAuthIntakeMappingUpdateData struct {
	// Attributes to update on an AWS cloud authentication intake mapping. At least one attribute must be provided.
	Attributes AWSCloudAuthIntakeMappingUpdateAttributes `json:"attributes"`
	// Optional unique identifier of the intake mapping. When provided, it must match the `intake_mapping_id` path parameter; a mismatch returns `400 Bad Request`.
	Id *string `json:"id,omitempty"`
	// Type identifier for AWS cloud authentication intake mapping.
	Type AWSCloudAuthIntakeMappingType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAWSCloudAuthIntakeMappingUpdateData instantiates a new AWSCloudAuthIntakeMappingUpdateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAWSCloudAuthIntakeMappingUpdateData(attributes AWSCloudAuthIntakeMappingUpdateAttributes, typeVar AWSCloudAuthIntakeMappingType) *AWSCloudAuthIntakeMappingUpdateData {
	this := AWSCloudAuthIntakeMappingUpdateData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewAWSCloudAuthIntakeMappingUpdateDataWithDefaults instantiates a new AWSCloudAuthIntakeMappingUpdateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAWSCloudAuthIntakeMappingUpdateDataWithDefaults() *AWSCloudAuthIntakeMappingUpdateData {
	this := AWSCloudAuthIntakeMappingUpdateData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *AWSCloudAuthIntakeMappingUpdateData) GetAttributes() AWSCloudAuthIntakeMappingUpdateAttributes {
	if o == nil {
		var ret AWSCloudAuthIntakeMappingUpdateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingUpdateData) GetAttributesOk() (*AWSCloudAuthIntakeMappingUpdateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *AWSCloudAuthIntakeMappingUpdateData) SetAttributes(v AWSCloudAuthIntakeMappingUpdateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *AWSCloudAuthIntakeMappingUpdateData) GetId() string {
	if o == nil || o.Id == nil {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingUpdateData) GetIdOk() (*string, bool) {
	if o == nil || o.Id == nil {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *AWSCloudAuthIntakeMappingUpdateData) HasId() bool {
	return o != nil && o.Id != nil
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *AWSCloudAuthIntakeMappingUpdateData) SetId(v string) {
	o.Id = &v
}

// GetType returns the Type field value.
func (o *AWSCloudAuthIntakeMappingUpdateData) GetType() AWSCloudAuthIntakeMappingType {
	if o == nil {
		var ret AWSCloudAuthIntakeMappingType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingUpdateData) GetTypeOk() (*AWSCloudAuthIntakeMappingType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *AWSCloudAuthIntakeMappingUpdateData) SetType(v AWSCloudAuthIntakeMappingType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AWSCloudAuthIntakeMappingUpdateData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	if o.Id != nil {
		toSerialize["id"] = o.Id
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AWSCloudAuthIntakeMappingUpdateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *AWSCloudAuthIntakeMappingUpdateAttributes `json:"attributes"`
		Id         *string                                    `json:"id,omitempty"`
		Type       *AWSCloudAuthIntakeMappingType             `json:"type"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = all.Id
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
