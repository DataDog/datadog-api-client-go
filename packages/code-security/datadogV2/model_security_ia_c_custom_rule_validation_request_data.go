// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleValidationRequestData The rule to validate.
type SecurityIaCCustomRuleValidationRequestData struct {
	// The rule to validate.
	Attributes SecurityIaCCustomRuleValidationRequestAttributes `json:"attributes"`
	// The type of the request. The value is always `iac_custom_rule_validation_request`.
	Type SecurityIaCCustomRuleValidationRequestType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleValidationRequestData instantiates a new SecurityIaCCustomRuleValidationRequestData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleValidationRequestData(attributes SecurityIaCCustomRuleValidationRequestAttributes, typeVar SecurityIaCCustomRuleValidationRequestType) *SecurityIaCCustomRuleValidationRequestData {
	this := SecurityIaCCustomRuleValidationRequestData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewSecurityIaCCustomRuleValidationRequestDataWithDefaults instantiates a new SecurityIaCCustomRuleValidationRequestData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleValidationRequestDataWithDefaults() *SecurityIaCCustomRuleValidationRequestData {
	this := SecurityIaCCustomRuleValidationRequestData{}
	var typeVar SecurityIaCCustomRuleValidationRequestType = SECURITYIACCUSTOMRULEVALIDATIONREQUESTTYPE_IAC_CUSTOM_RULE_VALIDATION_REQUEST
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *SecurityIaCCustomRuleValidationRequestData) GetAttributes() SecurityIaCCustomRuleValidationRequestAttributes {
	if o == nil {
		var ret SecurityIaCCustomRuleValidationRequestAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationRequestData) GetAttributesOk() (*SecurityIaCCustomRuleValidationRequestAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *SecurityIaCCustomRuleValidationRequestData) SetAttributes(v SecurityIaCCustomRuleValidationRequestAttributes) {
	o.Attributes = v
}

// GetType returns the Type field value.
func (o *SecurityIaCCustomRuleValidationRequestData) GetType() SecurityIaCCustomRuleValidationRequestType {
	if o == nil {
		var ret SecurityIaCCustomRuleValidationRequestType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationRequestData) GetTypeOk() (*SecurityIaCCustomRuleValidationRequestType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SecurityIaCCustomRuleValidationRequestData) SetType(v SecurityIaCCustomRuleValidationRequestType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleValidationRequestData) MarshalJSON() ([]byte, error) {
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
func (o *SecurityIaCCustomRuleValidationRequestData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *SecurityIaCCustomRuleValidationRequestAttributes `json:"attributes"`
		Type       *SecurityIaCCustomRuleValidationRequestType       `json:"type"`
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
