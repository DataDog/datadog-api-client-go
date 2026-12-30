// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentDetectionRuleData A detection rule's Bits Security Analyst setting.
type SecurityAgentDetectionRuleData struct {
	// A detection rule's Bits Security Analyst setting.
	Attributes SecurityAgentDetectionRuleAttributes `json:"attributes"`
	// The ID of the detection rule.
	Id string `json:"id"`
	// The type of the resource. Always `security_agent_detection_rule`.
	Type SecurityAgentDetectionRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentDetectionRuleData instantiates a new SecurityAgentDetectionRuleData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentDetectionRuleData(attributes SecurityAgentDetectionRuleAttributes, id string, typeVar SecurityAgentDetectionRuleType) *SecurityAgentDetectionRuleData {
	this := SecurityAgentDetectionRuleData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewSecurityAgentDetectionRuleDataWithDefaults instantiates a new SecurityAgentDetectionRuleData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentDetectionRuleDataWithDefaults() *SecurityAgentDetectionRuleData {
	this := SecurityAgentDetectionRuleData{}
	var typeVar SecurityAgentDetectionRuleType = SECURITYAGENTDETECTIONRULETYPE_SECURITY_AGENT_DETECTION_RULE
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *SecurityAgentDetectionRuleData) GetAttributes() SecurityAgentDetectionRuleAttributes {
	if o == nil {
		var ret SecurityAgentDetectionRuleAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleData) GetAttributesOk() (*SecurityAgentDetectionRuleAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *SecurityAgentDetectionRuleData) SetAttributes(v SecurityAgentDetectionRuleAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *SecurityAgentDetectionRuleData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *SecurityAgentDetectionRuleData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *SecurityAgentDetectionRuleData) GetType() SecurityAgentDetectionRuleType {
	if o == nil {
		var ret SecurityAgentDetectionRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleData) GetTypeOk() (*SecurityAgentDetectionRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SecurityAgentDetectionRuleData) SetType(v SecurityAgentDetectionRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentDetectionRuleData) MarshalJSON() ([]byte, error) {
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
func (o *SecurityAgentDetectionRuleData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *SecurityAgentDetectionRuleAttributes `json:"attributes"`
		Id         *string                               `json:"id"`
		Type       *SecurityAgentDetectionRuleType       `json:"type"`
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
