// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentActionConnectionUpdateAttributes Attributes for setting an external tool action connection binding.
type SecurityAgentActionConnectionUpdateAttributes struct {
	// Workflow Automation action connection UUID to bind to this external source.
	ConnectionId uuid.UUID `json:"connection_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentActionConnectionUpdateAttributes instantiates a new SecurityAgentActionConnectionUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentActionConnectionUpdateAttributes(connectionId uuid.UUID) *SecurityAgentActionConnectionUpdateAttributes {
	this := SecurityAgentActionConnectionUpdateAttributes{}
	this.ConnectionId = connectionId
	return &this
}

// NewSecurityAgentActionConnectionUpdateAttributesWithDefaults instantiates a new SecurityAgentActionConnectionUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentActionConnectionUpdateAttributesWithDefaults() *SecurityAgentActionConnectionUpdateAttributes {
	this := SecurityAgentActionConnectionUpdateAttributes{}
	return &this
}

// GetConnectionId returns the ConnectionId field value.
func (o *SecurityAgentActionConnectionUpdateAttributes) GetConnectionId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ConnectionId
}

// GetConnectionIdOk returns a tuple with the ConnectionId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentActionConnectionUpdateAttributes) GetConnectionIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConnectionId, true
}

// SetConnectionId sets field value.
func (o *SecurityAgentActionConnectionUpdateAttributes) SetConnectionId(v uuid.UUID) {
	o.ConnectionId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentActionConnectionUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["connection_id"] = o.ConnectionId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentActionConnectionUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConnectionId *uuid.UUID `json:"connection_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ConnectionId == nil {
		return fmt.Errorf("required field connection_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"connection_id"})
	} else {
		return err
	}
	o.ConnectionId = *all.ConnectionId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
