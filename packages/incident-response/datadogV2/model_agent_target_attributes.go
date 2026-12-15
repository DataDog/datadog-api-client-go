// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AgentTargetAttributes Attributes of an agent escalation target. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
type AgentTargetAttributes struct {
	// Server-defined display name of the agent target, currently `Bits Investigation`. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
	DisplayName string `json:"display_name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTargetAttributes instantiates a new AgentTargetAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTargetAttributes(displayName string) *AgentTargetAttributes {
	this := AgentTargetAttributes{}
	this.DisplayName = displayName
	return &this
}

// NewAgentTargetAttributesWithDefaults instantiates a new AgentTargetAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTargetAttributesWithDefaults() *AgentTargetAttributes {
	this := AgentTargetAttributes{}
	return &this
}

// GetDisplayName returns the DisplayName field value.
func (o *AgentTargetAttributes) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *AgentTargetAttributes) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value.
func (o *AgentTargetAttributes) SetDisplayName(v string) {
	o.DisplayName = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTargetAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["display_name"] = o.DisplayName

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTargetAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DisplayName *string `json:"display_name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DisplayName == nil {
		return fmt.Errorf("required field display_name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"display_name"})
	} else {
		return err
	}
	o.DisplayName = *all.DisplayName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
