// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AutomationRuleActionData Configuration for the action to execute, dependent on the action type.
type AutomationRuleActionData struct {
	// The type of AI agent to assign. Required when the action type is `ASSIGN_AGENT`.
	AgentType *string `json:"agent_type,omitempty"`
	// The identifier of the AI agent to assign to the work item. Required when the action type is `ASSIGN_AGENT`.
	AssignedAgentId *string `json:"assigned_agent_id,omitempty"`
	// The handle of the Datadog workflow to execute. Required when the action type is `EXECUTE_WORKFLOW`.
	Handle *string `json:"handle,omitempty"`
	// Target third-party integration type for a `ROUTE_TO_INTEGRATION` action. Derived server-side from the referenced integration template.
	IntegrationType *AutomationRuleActionIntegrationType `json:"integration_type,omitempty"`
	// Identifier of the integration template to route matching work items to. Required when the action type is `ROUTE_TO_INTEGRATION`.
	TemplateId *uuid.UUID `json:"template_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAutomationRuleActionData instantiates a new AutomationRuleActionData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAutomationRuleActionData() *AutomationRuleActionData {
	this := AutomationRuleActionData{}
	return &this
}

// NewAutomationRuleActionDataWithDefaults instantiates a new AutomationRuleActionData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAutomationRuleActionDataWithDefaults() *AutomationRuleActionData {
	this := AutomationRuleActionData{}
	return &this
}

// GetAgentType returns the AgentType field value if set, zero value otherwise.
func (o *AutomationRuleActionData) GetAgentType() string {
	if o == nil || o.AgentType == nil {
		var ret string
		return ret
	}
	return *o.AgentType
}

// GetAgentTypeOk returns a tuple with the AgentType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutomationRuleActionData) GetAgentTypeOk() (*string, bool) {
	if o == nil || o.AgentType == nil {
		return nil, false
	}
	return o.AgentType, true
}

// HasAgentType returns a boolean if a field has been set.
func (o *AutomationRuleActionData) HasAgentType() bool {
	return o != nil && o.AgentType != nil
}

// SetAgentType gets a reference to the given string and assigns it to the AgentType field.
func (o *AutomationRuleActionData) SetAgentType(v string) {
	o.AgentType = &v
}

// GetAssignedAgentId returns the AssignedAgentId field value if set, zero value otherwise.
func (o *AutomationRuleActionData) GetAssignedAgentId() string {
	if o == nil || o.AssignedAgentId == nil {
		var ret string
		return ret
	}
	return *o.AssignedAgentId
}

// GetAssignedAgentIdOk returns a tuple with the AssignedAgentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutomationRuleActionData) GetAssignedAgentIdOk() (*string, bool) {
	if o == nil || o.AssignedAgentId == nil {
		return nil, false
	}
	return o.AssignedAgentId, true
}

// HasAssignedAgentId returns a boolean if a field has been set.
func (o *AutomationRuleActionData) HasAssignedAgentId() bool {
	return o != nil && o.AssignedAgentId != nil
}

// SetAssignedAgentId gets a reference to the given string and assigns it to the AssignedAgentId field.
func (o *AutomationRuleActionData) SetAssignedAgentId(v string) {
	o.AssignedAgentId = &v
}

// GetHandle returns the Handle field value if set, zero value otherwise.
func (o *AutomationRuleActionData) GetHandle() string {
	if o == nil || o.Handle == nil {
		var ret string
		return ret
	}
	return *o.Handle
}

// GetHandleOk returns a tuple with the Handle field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutomationRuleActionData) GetHandleOk() (*string, bool) {
	if o == nil || o.Handle == nil {
		return nil, false
	}
	return o.Handle, true
}

// HasHandle returns a boolean if a field has been set.
func (o *AutomationRuleActionData) HasHandle() bool {
	return o != nil && o.Handle != nil
}

// SetHandle gets a reference to the given string and assigns it to the Handle field.
func (o *AutomationRuleActionData) SetHandle(v string) {
	o.Handle = &v
}

// GetIntegrationType returns the IntegrationType field value if set, zero value otherwise.
func (o *AutomationRuleActionData) GetIntegrationType() AutomationRuleActionIntegrationType {
	if o == nil || o.IntegrationType == nil {
		var ret AutomationRuleActionIntegrationType
		return ret
	}
	return *o.IntegrationType
}

// GetIntegrationTypeOk returns a tuple with the IntegrationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutomationRuleActionData) GetIntegrationTypeOk() (*AutomationRuleActionIntegrationType, bool) {
	if o == nil || o.IntegrationType == nil {
		return nil, false
	}
	return o.IntegrationType, true
}

// HasIntegrationType returns a boolean if a field has been set.
func (o *AutomationRuleActionData) HasIntegrationType() bool {
	return o != nil && o.IntegrationType != nil
}

// SetIntegrationType gets a reference to the given AutomationRuleActionIntegrationType and assigns it to the IntegrationType field.
func (o *AutomationRuleActionData) SetIntegrationType(v AutomationRuleActionIntegrationType) {
	o.IntegrationType = &v
}

// GetTemplateId returns the TemplateId field value if set, zero value otherwise.
func (o *AutomationRuleActionData) GetTemplateId() uuid.UUID {
	if o == nil || o.TemplateId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.TemplateId
}

// GetTemplateIdOk returns a tuple with the TemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutomationRuleActionData) GetTemplateIdOk() (*uuid.UUID, bool) {
	if o == nil || o.TemplateId == nil {
		return nil, false
	}
	return o.TemplateId, true
}

// HasTemplateId returns a boolean if a field has been set.
func (o *AutomationRuleActionData) HasTemplateId() bool {
	return o != nil && o.TemplateId != nil
}

// SetTemplateId gets a reference to the given uuid.UUID and assigns it to the TemplateId field.
func (o *AutomationRuleActionData) SetTemplateId(v uuid.UUID) {
	o.TemplateId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AutomationRuleActionData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AgentType != nil {
		toSerialize["agent_type"] = o.AgentType
	}
	if o.AssignedAgentId != nil {
		toSerialize["assigned_agent_id"] = o.AssignedAgentId
	}
	if o.Handle != nil {
		toSerialize["handle"] = o.Handle
	}
	if o.IntegrationType != nil {
		toSerialize["integration_type"] = o.IntegrationType
	}
	if o.TemplateId != nil {
		toSerialize["template_id"] = o.TemplateId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AutomationRuleActionData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AgentType       *string                              `json:"agent_type,omitempty"`
		AssignedAgentId *string                              `json:"assigned_agent_id,omitempty"`
		Handle          *string                              `json:"handle,omitempty"`
		IntegrationType *AutomationRuleActionIntegrationType `json:"integration_type,omitempty"`
		TemplateId      *uuid.UUID                           `json:"template_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"agent_type", "assigned_agent_id", "handle", "integration_type", "template_id"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AgentType = all.AgentType
	o.AssignedAgentId = all.AssignedAgentId
	o.Handle = all.Handle
	if all.IntegrationType != nil && !all.IntegrationType.IsValid() {
		hasInvalidField = true
	} else {
		o.IntegrationType = all.IntegrationType
	}
	o.TemplateId = all.TemplateId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
