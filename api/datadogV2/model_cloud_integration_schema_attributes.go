// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudIntegrationSchemaAttributes Attributes of a cloud integration schema.
type CloudIntegrationSchemaAttributes struct {
	// Draft-07 JSON schema driving validation and UI forms for the integration's settings and secrets.
	Schema interface{} `json:"schema"`
	// Numeric source type ID of the integration, for ecosystem interop.
	SourceTypeId *int32 `json:"source_type_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCloudIntegrationSchemaAttributes instantiates a new CloudIntegrationSchemaAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCloudIntegrationSchemaAttributes(schema interface{}) *CloudIntegrationSchemaAttributes {
	this := CloudIntegrationSchemaAttributes{}
	this.Schema = schema
	return &this
}

// NewCloudIntegrationSchemaAttributesWithDefaults instantiates a new CloudIntegrationSchemaAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCloudIntegrationSchemaAttributesWithDefaults() *CloudIntegrationSchemaAttributes {
	this := CloudIntegrationSchemaAttributes{}
	return &this
}

// GetSchema returns the Schema field value.
func (o *CloudIntegrationSchemaAttributes) GetSchema() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Schema
}

// GetSchemaOk returns a tuple with the Schema field value
// and a boolean to check if the value has been set.
func (o *CloudIntegrationSchemaAttributes) GetSchemaOk() (*interface{}, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Schema, true
}

// SetSchema sets field value.
func (o *CloudIntegrationSchemaAttributes) SetSchema(v interface{}) {
	o.Schema = v
}

// GetSourceTypeId returns the SourceTypeId field value if set, zero value otherwise.
func (o *CloudIntegrationSchemaAttributes) GetSourceTypeId() int32 {
	if o == nil || o.SourceTypeId == nil {
		var ret int32
		return ret
	}
	return *o.SourceTypeId
}

// GetSourceTypeIdOk returns a tuple with the SourceTypeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudIntegrationSchemaAttributes) GetSourceTypeIdOk() (*int32, bool) {
	if o == nil || o.SourceTypeId == nil {
		return nil, false
	}
	return o.SourceTypeId, true
}

// HasSourceTypeId returns a boolean if a field has been set.
func (o *CloudIntegrationSchemaAttributes) HasSourceTypeId() bool {
	return o != nil && o.SourceTypeId != nil
}

// SetSourceTypeId gets a reference to the given int32 and assigns it to the SourceTypeId field.
func (o *CloudIntegrationSchemaAttributes) SetSourceTypeId(v int32) {
	o.SourceTypeId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CloudIntegrationSchemaAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["schema"] = o.Schema
	if o.SourceTypeId != nil {
		toSerialize["source_type_id"] = o.SourceTypeId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CloudIntegrationSchemaAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Schema       *interface{} `json:"schema"`
		SourceTypeId *int32       `json:"source_type_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Schema == nil {
		return fmt.Errorf("required field schema missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"schema", "source_type_id"})
	} else {
		return err
	}
	o.Schema = *all.Schema
	o.SourceTypeId = all.SourceTypeId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
