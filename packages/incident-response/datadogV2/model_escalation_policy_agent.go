// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EscalationPolicyAgent Included resource for an agent escalation target. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
type EscalationPolicyAgent struct {
	// Attributes of an agent escalation target. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
	Attributes AgentTargetAttributes `json:"attributes"`
	// Specifies the unique identifier of the agent target. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
	Id string `json:"id"`
	// Indicates that the resource is an `agent` target. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
	Type AgentTargetType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEscalationPolicyAgent instantiates a new EscalationPolicyAgent object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEscalationPolicyAgent(attributes AgentTargetAttributes, id string, typeVar AgentTargetType) *EscalationPolicyAgent {
	this := EscalationPolicyAgent{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewEscalationPolicyAgentWithDefaults instantiates a new EscalationPolicyAgent object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEscalationPolicyAgentWithDefaults() *EscalationPolicyAgent {
	this := EscalationPolicyAgent{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *EscalationPolicyAgent) GetAttributes() AgentTargetAttributes {
	if o == nil {
		var ret AgentTargetAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *EscalationPolicyAgent) GetAttributesOk() (*AgentTargetAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *EscalationPolicyAgent) SetAttributes(v AgentTargetAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *EscalationPolicyAgent) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *EscalationPolicyAgent) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *EscalationPolicyAgent) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *EscalationPolicyAgent) GetType() AgentTargetType {
	if o == nil {
		var ret AgentTargetType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EscalationPolicyAgent) GetTypeOk() (*AgentTargetType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EscalationPolicyAgent) SetType(v AgentTargetType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EscalationPolicyAgent) MarshalJSON() ([]byte, error) {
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
func (o *EscalationPolicyAgent) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *AgentTargetAttributes `json:"attributes"`
		Id         *string                `json:"id"`
		Type       *AgentTargetType       `json:"type"`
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
