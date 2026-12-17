// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudIntegrationSchemaResponseData Data envelope of a cloud integration schema.
type CloudIntegrationSchemaResponseData struct {
	// Attributes of a cloud integration schema.
	Attributes CloudIntegrationSchemaAttributes `json:"attributes"`
	// The integration slug the schema belongs to.
	Id string `json:"id"`
	// The type of the cloud integration schema resource. Always `integration-schema`.
	Type CloudIntegrationSchemaType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCloudIntegrationSchemaResponseData instantiates a new CloudIntegrationSchemaResponseData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCloudIntegrationSchemaResponseData(attributes CloudIntegrationSchemaAttributes, id string, typeVar CloudIntegrationSchemaType) *CloudIntegrationSchemaResponseData {
	this := CloudIntegrationSchemaResponseData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewCloudIntegrationSchemaResponseDataWithDefaults instantiates a new CloudIntegrationSchemaResponseData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCloudIntegrationSchemaResponseDataWithDefaults() *CloudIntegrationSchemaResponseData {
	this := CloudIntegrationSchemaResponseData{}
	var typeVar CloudIntegrationSchemaType = CLOUDINTEGRATIONSCHEMATYPE_INTEGRATION_SCHEMA
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *CloudIntegrationSchemaResponseData) GetAttributes() CloudIntegrationSchemaAttributes {
	if o == nil {
		var ret CloudIntegrationSchemaAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *CloudIntegrationSchemaResponseData) GetAttributesOk() (*CloudIntegrationSchemaAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *CloudIntegrationSchemaResponseData) SetAttributes(v CloudIntegrationSchemaAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *CloudIntegrationSchemaResponseData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *CloudIntegrationSchemaResponseData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *CloudIntegrationSchemaResponseData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *CloudIntegrationSchemaResponseData) GetType() CloudIntegrationSchemaType {
	if o == nil {
		var ret CloudIntegrationSchemaType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *CloudIntegrationSchemaResponseData) GetTypeOk() (*CloudIntegrationSchemaType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *CloudIntegrationSchemaResponseData) SetType(v CloudIntegrationSchemaType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CloudIntegrationSchemaResponseData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CloudIntegrationSchemaResponseData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *CloudIntegrationSchemaAttributes `json:"attributes"`
		Id         *string                           `json:"id"`
		Type       *CloudIntegrationSchemaType       `json:"type"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = *all.Id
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
