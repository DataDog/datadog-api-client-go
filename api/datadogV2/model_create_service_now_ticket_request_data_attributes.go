// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateServiceNowTicketRequestDataAttributes Attributes of the ServiceNow ticket to create.
type CreateServiceNowTicketRequestDataAttributes struct {
	// Unique identifier of the Datadog user assigned to the case backing the ServiceNow ticket.
	AssigneeId *string `json:"assignee_id,omitempty"`
	// Description of the ServiceNow ticket. If not provided, the description will be automatically generated.
	Description *string `json:"description,omitempty"`
	// Due date of the case backing the ServiceNow ticket, in `YYYY-MM-DD` format. If not provided, the earliest due date of the findings is used, and the case has no due date when none of the findings has one.
	DueDate *string `json:"due_date,omitempty"`
	// Work item priority
	Priority *CasePriority `json:"priority,omitempty"`
	// Title of the ServiceNow ticket. If not provided, the title will be automatically generated.
	Title *string `json:"title,omitempty"`
	// Unique identifier of the Work Management work item type of the case backing the ServiceNow ticket. If not provided, the work item type is Security case type (`00000000-0000-0000-0000-000000000003`).
	TypeId *uuid.UUID `json:"type_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCreateServiceNowTicketRequestDataAttributes instantiates a new CreateServiceNowTicketRequestDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateServiceNowTicketRequestDataAttributes() *CreateServiceNowTicketRequestDataAttributes {
	this := CreateServiceNowTicketRequestDataAttributes{}
	var priority CasePriority = CASEPRIORITY_NOT_DEFINED
	this.Priority = &priority
	return &this
}

// NewCreateServiceNowTicketRequestDataAttributesWithDefaults instantiates a new CreateServiceNowTicketRequestDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateServiceNowTicketRequestDataAttributesWithDefaults() *CreateServiceNowTicketRequestDataAttributes {
	this := CreateServiceNowTicketRequestDataAttributes{}
	var priority CasePriority = CASEPRIORITY_NOT_DEFINED
	this.Priority = &priority
	return &this
}

// GetAssigneeId returns the AssigneeId field value if set, zero value otherwise.
func (o *CreateServiceNowTicketRequestDataAttributes) GetAssigneeId() string {
	if o == nil || o.AssigneeId == nil {
		var ret string
		return ret
	}
	return *o.AssigneeId
}

// GetAssigneeIdOk returns a tuple with the AssigneeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) GetAssigneeIdOk() (*string, bool) {
	if o == nil || o.AssigneeId == nil {
		return nil, false
	}
	return o.AssigneeId, true
}

// HasAssigneeId returns a boolean if a field has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) HasAssigneeId() bool {
	return o != nil && o.AssigneeId != nil
}

// SetAssigneeId gets a reference to the given string and assigns it to the AssigneeId field.
func (o *CreateServiceNowTicketRequestDataAttributes) SetAssigneeId(v string) {
	o.AssigneeId = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateServiceNowTicketRequestDataAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CreateServiceNowTicketRequestDataAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetDueDate returns the DueDate field value if set, zero value otherwise.
func (o *CreateServiceNowTicketRequestDataAttributes) GetDueDate() string {
	if o == nil || o.DueDate == nil {
		var ret string
		return ret
	}
	return *o.DueDate
}

// GetDueDateOk returns a tuple with the DueDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) GetDueDateOk() (*string, bool) {
	if o == nil || o.DueDate == nil {
		return nil, false
	}
	return o.DueDate, true
}

// HasDueDate returns a boolean if a field has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) HasDueDate() bool {
	return o != nil && o.DueDate != nil
}

// SetDueDate gets a reference to the given string and assigns it to the DueDate field.
func (o *CreateServiceNowTicketRequestDataAttributes) SetDueDate(v string) {
	o.DueDate = &v
}

// GetPriority returns the Priority field value if set, zero value otherwise.
func (o *CreateServiceNowTicketRequestDataAttributes) GetPriority() CasePriority {
	if o == nil || o.Priority == nil {
		var ret CasePriority
		return ret
	}
	return *o.Priority
}

// GetPriorityOk returns a tuple with the Priority field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) GetPriorityOk() (*CasePriority, bool) {
	if o == nil || o.Priority == nil {
		return nil, false
	}
	return o.Priority, true
}

// HasPriority returns a boolean if a field has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) HasPriority() bool {
	return o != nil && o.Priority != nil
}

// SetPriority gets a reference to the given CasePriority and assigns it to the Priority field.
func (o *CreateServiceNowTicketRequestDataAttributes) SetPriority(v CasePriority) {
	o.Priority = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *CreateServiceNowTicketRequestDataAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *CreateServiceNowTicketRequestDataAttributes) SetTitle(v string) {
	o.Title = &v
}

// GetTypeId returns the TypeId field value if set, zero value otherwise.
func (o *CreateServiceNowTicketRequestDataAttributes) GetTypeId() uuid.UUID {
	if o == nil || o.TypeId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.TypeId
}

// GetTypeIdOk returns a tuple with the TypeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) GetTypeIdOk() (*uuid.UUID, bool) {
	if o == nil || o.TypeId == nil {
		return nil, false
	}
	return o.TypeId, true
}

// HasTypeId returns a boolean if a field has been set.
func (o *CreateServiceNowTicketRequestDataAttributes) HasTypeId() bool {
	return o != nil && o.TypeId != nil
}

// SetTypeId gets a reference to the given uuid.UUID and assigns it to the TypeId field.
func (o *CreateServiceNowTicketRequestDataAttributes) SetTypeId(v uuid.UUID) {
	o.TypeId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateServiceNowTicketRequestDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AssigneeId != nil {
		toSerialize["assignee_id"] = o.AssigneeId
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.DueDate != nil {
		toSerialize["due_date"] = o.DueDate
	}
	if o.Priority != nil {
		toSerialize["priority"] = o.Priority
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.TypeId != nil {
		toSerialize["type_id"] = o.TypeId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateServiceNowTicketRequestDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AssigneeId  *string       `json:"assignee_id,omitempty"`
		Description *string       `json:"description,omitempty"`
		DueDate     *string       `json:"due_date,omitempty"`
		Priority    *CasePriority `json:"priority,omitempty"`
		Title       *string       `json:"title,omitempty"`
		TypeId      *uuid.UUID    `json:"type_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"assignee_id", "description", "due_date", "priority", "title", "type_id"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AssigneeId = all.AssigneeId
	o.Description = all.Description
	o.DueDate = all.DueDate
	if all.Priority != nil && !all.Priority.IsValid() {
		hasInvalidField = true
	} else {
		o.Priority = all.Priority
	}
	o.Title = all.Title
	o.TypeId = all.TypeId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
