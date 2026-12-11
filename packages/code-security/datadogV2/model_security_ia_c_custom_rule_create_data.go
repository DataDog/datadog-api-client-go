// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleCreateData The IaC custom rule to create.
type SecurityIaCCustomRuleCreateData struct {
	// The attributes of the IaC custom rule to create.
	Attributes SecurityIaCCustomRuleCreateAttributes `json:"attributes"`
	// The ID of the rule: `custom-` followed by lowercase letters, digits, and single hyphens,
	// at most 128 characters.
	// When you omit it, the API builds `custom-{platform}-{provider}-{name}` from the attributes.
	Id *string `json:"id,omitempty"`
	// The type of the resource. The value is always `iac_custom_rules`.
	Type SecurityIaCCustomRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleCreateData instantiates a new SecurityIaCCustomRuleCreateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleCreateData(attributes SecurityIaCCustomRuleCreateAttributes, typeVar SecurityIaCCustomRuleType) *SecurityIaCCustomRuleCreateData {
	this := SecurityIaCCustomRuleCreateData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewSecurityIaCCustomRuleCreateDataWithDefaults instantiates a new SecurityIaCCustomRuleCreateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleCreateDataWithDefaults() *SecurityIaCCustomRuleCreateData {
	this := SecurityIaCCustomRuleCreateData{}
	var typeVar SecurityIaCCustomRuleType = SECURITYIACCUSTOMRULETYPE_IAC_CUSTOM_RULES
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *SecurityIaCCustomRuleCreateData) GetAttributes() SecurityIaCCustomRuleCreateAttributes {
	if o == nil {
		var ret SecurityIaCCustomRuleCreateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateData) GetAttributesOk() (*SecurityIaCCustomRuleCreateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *SecurityIaCCustomRuleCreateData) SetAttributes(v SecurityIaCCustomRuleCreateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleCreateData) GetId() string {
	if o == nil || o.Id == nil {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateData) GetIdOk() (*string, bool) {
	if o == nil || o.Id == nil {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleCreateData) HasId() bool {
	return o != nil && o.Id != nil
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *SecurityIaCCustomRuleCreateData) SetId(v string) {
	o.Id = &v
}

// GetType returns the Type field value.
func (o *SecurityIaCCustomRuleCreateData) GetType() SecurityIaCCustomRuleType {
	if o == nil {
		var ret SecurityIaCCustomRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateData) GetTypeOk() (*SecurityIaCCustomRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SecurityIaCCustomRuleCreateData) SetType(v SecurityIaCCustomRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleCreateData) MarshalJSON() ([]byte, error) {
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
func (o *SecurityIaCCustomRuleCreateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *SecurityIaCCustomRuleCreateAttributes `json:"attributes"`
		Id         *string                                `json:"id,omitempty"`
		Type       *SecurityIaCCustomRuleType             `json:"type"`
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
