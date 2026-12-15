// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ServiceNowTicketCreateAttributes ServiceNow ticket creation attributes. Either set `template_id`, or set `instance_name`.
type ServiceNowTicketCreateAttributes struct {
	// ServiceNow assignment group. Ignored when `template_id` is set.
	AssignmentGroup *string `json:"assignment_group,omitempty"`
	// ServiceNow instance name. Required unless `template_id` is set. Ignored when `template_id` is set.
	InstanceName *string `json:"instance_name,omitempty"`
	// ID of the ServiceNow integration template to create the ticket from. The template supplies the instance, the assignment group, and the impact and urgency mapped from the case priority. It must be a ServiceNow template for cases, and the work item must be a case that doesn't already sync with another ticket.
	TemplateId *uuid.UUID `json:"template_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewServiceNowTicketCreateAttributes instantiates a new ServiceNowTicketCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewServiceNowTicketCreateAttributes() *ServiceNowTicketCreateAttributes {
	this := ServiceNowTicketCreateAttributes{}
	return &this
}

// NewServiceNowTicketCreateAttributesWithDefaults instantiates a new ServiceNowTicketCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewServiceNowTicketCreateAttributesWithDefaults() *ServiceNowTicketCreateAttributes {
	this := ServiceNowTicketCreateAttributes{}
	return &this
}

// GetAssignmentGroup returns the AssignmentGroup field value if set, zero value otherwise.
func (o *ServiceNowTicketCreateAttributes) GetAssignmentGroup() string {
	if o == nil || o.AssignmentGroup == nil {
		var ret string
		return ret
	}
	return *o.AssignmentGroup
}

// GetAssignmentGroupOk returns a tuple with the AssignmentGroup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceNowTicketCreateAttributes) GetAssignmentGroupOk() (*string, bool) {
	if o == nil || o.AssignmentGroup == nil {
		return nil, false
	}
	return o.AssignmentGroup, true
}

// HasAssignmentGroup returns a boolean if a field has been set.
func (o *ServiceNowTicketCreateAttributes) HasAssignmentGroup() bool {
	return o != nil && o.AssignmentGroup != nil
}

// SetAssignmentGroup gets a reference to the given string and assigns it to the AssignmentGroup field.
func (o *ServiceNowTicketCreateAttributes) SetAssignmentGroup(v string) {
	o.AssignmentGroup = &v
}

// GetInstanceName returns the InstanceName field value if set, zero value otherwise.
func (o *ServiceNowTicketCreateAttributes) GetInstanceName() string {
	if o == nil || o.InstanceName == nil {
		var ret string
		return ret
	}
	return *o.InstanceName
}

// GetInstanceNameOk returns a tuple with the InstanceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceNowTicketCreateAttributes) GetInstanceNameOk() (*string, bool) {
	if o == nil || o.InstanceName == nil {
		return nil, false
	}
	return o.InstanceName, true
}

// HasInstanceName returns a boolean if a field has been set.
func (o *ServiceNowTicketCreateAttributes) HasInstanceName() bool {
	return o != nil && o.InstanceName != nil
}

// SetInstanceName gets a reference to the given string and assigns it to the InstanceName field.
func (o *ServiceNowTicketCreateAttributes) SetInstanceName(v string) {
	o.InstanceName = &v
}

// GetTemplateId returns the TemplateId field value if set, zero value otherwise.
func (o *ServiceNowTicketCreateAttributes) GetTemplateId() uuid.UUID {
	if o == nil || o.TemplateId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.TemplateId
}

// GetTemplateIdOk returns a tuple with the TemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceNowTicketCreateAttributes) GetTemplateIdOk() (*uuid.UUID, bool) {
	if o == nil || o.TemplateId == nil {
		return nil, false
	}
	return o.TemplateId, true
}

// HasTemplateId returns a boolean if a field has been set.
func (o *ServiceNowTicketCreateAttributes) HasTemplateId() bool {
	return o != nil && o.TemplateId != nil
}

// SetTemplateId gets a reference to the given uuid.UUID and assigns it to the TemplateId field.
func (o *ServiceNowTicketCreateAttributes) SetTemplateId(v uuid.UUID) {
	o.TemplateId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ServiceNowTicketCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AssignmentGroup != nil {
		toSerialize["assignment_group"] = o.AssignmentGroup
	}
	if o.InstanceName != nil {
		toSerialize["instance_name"] = o.InstanceName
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
func (o *ServiceNowTicketCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AssignmentGroup *string    `json:"assignment_group,omitempty"`
		InstanceName    *string    `json:"instance_name,omitempty"`
		TemplateId      *uuid.UUID `json:"template_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"assignment_group", "instance_name", "template_id"})
	} else {
		return err
	}
	o.AssignmentGroup = all.AssignmentGroup
	o.InstanceName = all.InstanceName
	o.TemplateId = all.TemplateId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
