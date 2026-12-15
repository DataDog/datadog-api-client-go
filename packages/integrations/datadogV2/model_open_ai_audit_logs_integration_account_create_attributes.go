// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationAccountCreateAttributes Writable attributes used to create an OpenAI Audit Logs integration account.
type OpenAIAuditLogsIntegrationAccountCreateAttributes struct {
	// Authentication for creating the OpenAI Audit Logs integration account. Exactly one method is set.
	Authentication OpenAIAuditLogsIntegrationAccountAuthenticationRequest `json:"authentication"`
	// Data Datadog collects from OpenAI Audit Logs, keyed by dataflow ID. Set `enabled` to start or stop a dataflow. Creating an account requires `openai-audit-logs` with `enabled` set explicitly. On update, omitted fields keep their current values. Every dataflow requires audit logging to be enabled in your OpenAI organization. If you enable a dataflow without it, Datadog stores the setting but collects no data.
	Dataflows OpenAIAuditLogsIntegrationDataflowsRequest `json:"dataflows"`
	// Human-readable name of the OpenAI Audit Logs integration account.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOpenAIAuditLogsIntegrationAccountCreateAttributes instantiates a new OpenAIAuditLogsIntegrationAccountCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIAuditLogsIntegrationAccountCreateAttributes(authentication OpenAIAuditLogsIntegrationAccountAuthenticationRequest, dataflows OpenAIAuditLogsIntegrationDataflowsRequest, name string) *OpenAIAuditLogsIntegrationAccountCreateAttributes {
	this := OpenAIAuditLogsIntegrationAccountCreateAttributes{}
	this.Authentication = authentication
	this.Dataflows = dataflows
	this.Name = name
	return &this
}

// NewOpenAIAuditLogsIntegrationAccountCreateAttributesWithDefaults instantiates a new OpenAIAuditLogsIntegrationAccountCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIAuditLogsIntegrationAccountCreateAttributesWithDefaults() *OpenAIAuditLogsIntegrationAccountCreateAttributes {
	this := OpenAIAuditLogsIntegrationAccountCreateAttributes{}
	return &this
}

// GetAuthentication returns the Authentication field value.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) GetAuthentication() OpenAIAuditLogsIntegrationAccountAuthenticationRequest {
	if o == nil {
		var ret OpenAIAuditLogsIntegrationAccountAuthenticationRequest
		return ret
	}
	return o.Authentication
}

// GetAuthenticationOk returns a tuple with the Authentication field value
// and a boolean to check if the value has been set.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) GetAuthenticationOk() (*OpenAIAuditLogsIntegrationAccountAuthenticationRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Authentication, true
}

// SetAuthentication sets field value.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) SetAuthentication(v OpenAIAuditLogsIntegrationAccountAuthenticationRequest) {
	o.Authentication = v
}

// GetDataflows returns the Dataflows field value.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) GetDataflows() OpenAIAuditLogsIntegrationDataflowsRequest {
	if o == nil {
		var ret OpenAIAuditLogsIntegrationDataflowsRequest
		return ret
	}
	return o.Dataflows
}

// GetDataflowsOk returns a tuple with the Dataflows field value
// and a boolean to check if the value has been set.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) GetDataflowsOk() (*OpenAIAuditLogsIntegrationDataflowsRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Dataflows, true
}

// SetDataflows sets field value.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) SetDataflows(v OpenAIAuditLogsIntegrationDataflowsRequest) {
	o.Dataflows = v
}

// GetName returns the Name field value.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIAuditLogsIntegrationAccountCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["authentication"] = o.Authentication
	toSerialize["dataflows"] = o.Dataflows
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIAuditLogsIntegrationAccountCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Authentication *OpenAIAuditLogsIntegrationAccountAuthenticationRequest `json:"authentication"`
		Dataflows      *OpenAIAuditLogsIntegrationDataflowsRequest             `json:"dataflows"`
		Name           *string                                                 `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Authentication == nil {
		return fmt.Errorf("required field authentication missing")
	}
	if all.Dataflows == nil {
		return fmt.Errorf("required field dataflows missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"authentication", "dataflows", "name"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Authentication = *all.Authentication
	if all.Dataflows.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Dataflows = *all.Dataflows
	o.Name = *all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
