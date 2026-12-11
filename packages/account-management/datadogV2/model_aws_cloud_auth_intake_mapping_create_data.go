// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AWSCloudAuthIntakeMappingCreateData Data for creating an AWS cloud authentication intake mapping.
type AWSCloudAuthIntakeMappingCreateData struct {
	// Attributes for creating an AWS cloud authentication intake mapping.
	Attributes AWSCloudAuthIntakeMappingCreateAttributes `json:"attributes"`
	// Type identifier for AWS cloud authentication intake mapping.
	Type AWSCloudAuthIntakeMappingType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAWSCloudAuthIntakeMappingCreateData instantiates a new AWSCloudAuthIntakeMappingCreateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAWSCloudAuthIntakeMappingCreateData(attributes AWSCloudAuthIntakeMappingCreateAttributes, typeVar AWSCloudAuthIntakeMappingType) *AWSCloudAuthIntakeMappingCreateData {
	this := AWSCloudAuthIntakeMappingCreateData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewAWSCloudAuthIntakeMappingCreateDataWithDefaults instantiates a new AWSCloudAuthIntakeMappingCreateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAWSCloudAuthIntakeMappingCreateDataWithDefaults() *AWSCloudAuthIntakeMappingCreateData {
	this := AWSCloudAuthIntakeMappingCreateData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *AWSCloudAuthIntakeMappingCreateData) GetAttributes() AWSCloudAuthIntakeMappingCreateAttributes {
	if o == nil {
		var ret AWSCloudAuthIntakeMappingCreateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingCreateData) GetAttributesOk() (*AWSCloudAuthIntakeMappingCreateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *AWSCloudAuthIntakeMappingCreateData) SetAttributes(v AWSCloudAuthIntakeMappingCreateAttributes) {
	o.Attributes = v
}

// GetType returns the Type field value.
func (o *AWSCloudAuthIntakeMappingCreateData) GetType() AWSCloudAuthIntakeMappingType {
	if o == nil {
		var ret AWSCloudAuthIntakeMappingType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingCreateData) GetTypeOk() (*AWSCloudAuthIntakeMappingType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *AWSCloudAuthIntakeMappingCreateData) SetType(v AWSCloudAuthIntakeMappingType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AWSCloudAuthIntakeMappingCreateData) MarshalJSON() ([]byte, error) {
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
func (o *AWSCloudAuthIntakeMappingCreateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *AWSCloudAuthIntakeMappingCreateAttributes `json:"attributes"`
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
