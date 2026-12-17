// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerUpdateData Object for updating an API data scanner.
type ApplicationSecurityDataScannerUpdateData struct {
	// The attributes of the API data scanner, replacing the current ones. For a custom scanner, every attribute is
	// replaced: `name`, `tags` and at least one of `key` or `value` are required. For a Datadog default scanner, only
	// `is_enabled` is applied and the other attributes are ignored.
	Attributes ApplicationSecurityDataScannerUpdateAttributes `json:"attributes"`
	// The identifier of the API data scanner. Must match the `scanner_id` path parameter.
	Id string `json:"id"`
	// The type of the resource. The value should always be `application_security_data_scanner`.
	Type ApplicationSecurityDataScannerType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerUpdateData instantiates a new ApplicationSecurityDataScannerUpdateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerUpdateData(attributes ApplicationSecurityDataScannerUpdateAttributes, id string, typeVar ApplicationSecurityDataScannerType) *ApplicationSecurityDataScannerUpdateData {
	this := ApplicationSecurityDataScannerUpdateData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewApplicationSecurityDataScannerUpdateDataWithDefaults instantiates a new ApplicationSecurityDataScannerUpdateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerUpdateDataWithDefaults() *ApplicationSecurityDataScannerUpdateData {
	this := ApplicationSecurityDataScannerUpdateData{}
	var typeVar ApplicationSecurityDataScannerType = APPLICATIONSECURITYDATASCANNERTYPE_APPLICATION_SECURITY_DATA_SCANNER
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *ApplicationSecurityDataScannerUpdateData) GetAttributes() ApplicationSecurityDataScannerUpdateAttributes {
	if o == nil {
		var ret ApplicationSecurityDataScannerUpdateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateData) GetAttributesOk() (*ApplicationSecurityDataScannerUpdateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *ApplicationSecurityDataScannerUpdateData) SetAttributes(v ApplicationSecurityDataScannerUpdateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *ApplicationSecurityDataScannerUpdateData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ApplicationSecurityDataScannerUpdateData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *ApplicationSecurityDataScannerUpdateData) GetType() ApplicationSecurityDataScannerType {
	if o == nil {
		var ret ApplicationSecurityDataScannerType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateData) GetTypeOk() (*ApplicationSecurityDataScannerType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ApplicationSecurityDataScannerUpdateData) SetType(v ApplicationSecurityDataScannerType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerUpdateData) MarshalJSON() ([]byte, error) {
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
func (o *ApplicationSecurityDataScannerUpdateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *ApplicationSecurityDataScannerUpdateAttributes `json:"attributes"`
		Id         *string                                         `json:"id"`
		Type       *ApplicationSecurityDataScannerType             `json:"type"`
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
