// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentIntegrationConnectionAttributes Attributes of an integration connection.
type SecurityAgentIntegrationConnectionAttributes struct {
	// The ID of the Action Platform connection, a lowercase UUID. Its credentials are not checked. The connection
	// must exist, you must be able to view it, and its type must fit the tool. Connection groups are not
	// supported. To set it with an application key, turn on Actions API access for the key. If access to the
	// connection is restricted and Bits Security Analyst does not have it yet, you must be able to edit the
	// connection.
	ConnectionId string `json:"connection_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentIntegrationConnectionAttributes instantiates a new SecurityAgentIntegrationConnectionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentIntegrationConnectionAttributes(connectionId string) *SecurityAgentIntegrationConnectionAttributes {
	this := SecurityAgentIntegrationConnectionAttributes{}
	this.ConnectionId = connectionId
	return &this
}

// NewSecurityAgentIntegrationConnectionAttributesWithDefaults instantiates a new SecurityAgentIntegrationConnectionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentIntegrationConnectionAttributesWithDefaults() *SecurityAgentIntegrationConnectionAttributes {
	this := SecurityAgentIntegrationConnectionAttributes{}
	return &this
}

// GetConnectionId returns the ConnectionId field value.
func (o *SecurityAgentIntegrationConnectionAttributes) GetConnectionId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ConnectionId
}

// GetConnectionIdOk returns a tuple with the ConnectionId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentIntegrationConnectionAttributes) GetConnectionIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConnectionId, true
}

// SetConnectionId sets field value.
func (o *SecurityAgentIntegrationConnectionAttributes) SetConnectionId(v string) {
	o.ConnectionId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentIntegrationConnectionAttributes) MarshalJSON() ([]byte, error) {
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
func (o *SecurityAgentIntegrationConnectionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConnectionId *string `json:"connection_id"`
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
