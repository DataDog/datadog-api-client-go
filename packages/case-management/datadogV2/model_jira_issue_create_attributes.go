// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// JiraIssueCreateAttributes Jira issue creation attributes. Either set `template_id`, or set `jira_account_id`, `project_id`, and `issue_type_id`.
type JiraIssueCreateAttributes struct {
	// Additional Jira fields. When `template_id` is set, these fields override the fields the template fills in.
	Fields map[string]interface{} `json:"fields,omitempty"`
	// Jira issue type ID. Required unless `template_id` is set. Ignored when `template_id` is set.
	IssueTypeId *string `json:"issue_type_id,omitempty"`
	// Jira account ID. Required unless `template_id` is set. Ignored when `template_id` is set.
	JiraAccountId *string `json:"jira_account_id,omitempty"`
	// Jira project ID. Required unless `template_id` is set. Ignored when `template_id` is set.
	ProjectId *string `json:"project_id,omitempty"`
	// ID of the Jira integration template to create the issue from. The template supplies the Jira account, project, issue type, and fields. It must be a Jira template for cases, and the work item must be a case that doesn't already sync with another ticket.
	TemplateId *uuid.UUID `json:"template_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewJiraIssueCreateAttributes instantiates a new JiraIssueCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewJiraIssueCreateAttributes() *JiraIssueCreateAttributes {
	this := JiraIssueCreateAttributes{}
	return &this
}

// NewJiraIssueCreateAttributesWithDefaults instantiates a new JiraIssueCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewJiraIssueCreateAttributesWithDefaults() *JiraIssueCreateAttributes {
	this := JiraIssueCreateAttributes{}
	return &this
}

// GetFields returns the Fields field value if set, zero value otherwise.
func (o *JiraIssueCreateAttributes) GetFields() map[string]interface{} {
	if o == nil || o.Fields == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Fields
}

// GetFieldsOk returns a tuple with the Fields field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraIssueCreateAttributes) GetFieldsOk() (*map[string]interface{}, bool) {
	if o == nil || o.Fields == nil {
		return nil, false
	}
	return &o.Fields, true
}

// HasFields returns a boolean if a field has been set.
func (o *JiraIssueCreateAttributes) HasFields() bool {
	return o != nil && o.Fields != nil
}

// SetFields gets a reference to the given map[string]interface{} and assigns it to the Fields field.
func (o *JiraIssueCreateAttributes) SetFields(v map[string]interface{}) {
	o.Fields = v
}

// GetIssueTypeId returns the IssueTypeId field value if set, zero value otherwise.
func (o *JiraIssueCreateAttributes) GetIssueTypeId() string {
	if o == nil || o.IssueTypeId == nil {
		var ret string
		return ret
	}
	return *o.IssueTypeId
}

// GetIssueTypeIdOk returns a tuple with the IssueTypeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraIssueCreateAttributes) GetIssueTypeIdOk() (*string, bool) {
	if o == nil || o.IssueTypeId == nil {
		return nil, false
	}
	return o.IssueTypeId, true
}

// HasIssueTypeId returns a boolean if a field has been set.
func (o *JiraIssueCreateAttributes) HasIssueTypeId() bool {
	return o != nil && o.IssueTypeId != nil
}

// SetIssueTypeId gets a reference to the given string and assigns it to the IssueTypeId field.
func (o *JiraIssueCreateAttributes) SetIssueTypeId(v string) {
	o.IssueTypeId = &v
}

// GetJiraAccountId returns the JiraAccountId field value if set, zero value otherwise.
func (o *JiraIssueCreateAttributes) GetJiraAccountId() string {
	if o == nil || o.JiraAccountId == nil {
		var ret string
		return ret
	}
	return *o.JiraAccountId
}

// GetJiraAccountIdOk returns a tuple with the JiraAccountId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraIssueCreateAttributes) GetJiraAccountIdOk() (*string, bool) {
	if o == nil || o.JiraAccountId == nil {
		return nil, false
	}
	return o.JiraAccountId, true
}

// HasJiraAccountId returns a boolean if a field has been set.
func (o *JiraIssueCreateAttributes) HasJiraAccountId() bool {
	return o != nil && o.JiraAccountId != nil
}

// SetJiraAccountId gets a reference to the given string and assigns it to the JiraAccountId field.
func (o *JiraIssueCreateAttributes) SetJiraAccountId(v string) {
	o.JiraAccountId = &v
}

// GetProjectId returns the ProjectId field value if set, zero value otherwise.
func (o *JiraIssueCreateAttributes) GetProjectId() string {
	if o == nil || o.ProjectId == nil {
		var ret string
		return ret
	}
	return *o.ProjectId
}

// GetProjectIdOk returns a tuple with the ProjectId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraIssueCreateAttributes) GetProjectIdOk() (*string, bool) {
	if o == nil || o.ProjectId == nil {
		return nil, false
	}
	return o.ProjectId, true
}

// HasProjectId returns a boolean if a field has been set.
func (o *JiraIssueCreateAttributes) HasProjectId() bool {
	return o != nil && o.ProjectId != nil
}

// SetProjectId gets a reference to the given string and assigns it to the ProjectId field.
func (o *JiraIssueCreateAttributes) SetProjectId(v string) {
	o.ProjectId = &v
}

// GetTemplateId returns the TemplateId field value if set, zero value otherwise.
func (o *JiraIssueCreateAttributes) GetTemplateId() uuid.UUID {
	if o == nil || o.TemplateId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.TemplateId
}

// GetTemplateIdOk returns a tuple with the TemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraIssueCreateAttributes) GetTemplateIdOk() (*uuid.UUID, bool) {
	if o == nil || o.TemplateId == nil {
		return nil, false
	}
	return o.TemplateId, true
}

// HasTemplateId returns a boolean if a field has been set.
func (o *JiraIssueCreateAttributes) HasTemplateId() bool {
	return o != nil && o.TemplateId != nil
}

// SetTemplateId gets a reference to the given uuid.UUID and assigns it to the TemplateId field.
func (o *JiraIssueCreateAttributes) SetTemplateId(v uuid.UUID) {
	o.TemplateId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o JiraIssueCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Fields != nil {
		toSerialize["fields"] = o.Fields
	}
	if o.IssueTypeId != nil {
		toSerialize["issue_type_id"] = o.IssueTypeId
	}
	if o.JiraAccountId != nil {
		toSerialize["jira_account_id"] = o.JiraAccountId
	}
	if o.ProjectId != nil {
		toSerialize["project_id"] = o.ProjectId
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
func (o *JiraIssueCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Fields        map[string]interface{} `json:"fields,omitempty"`
		IssueTypeId   *string                `json:"issue_type_id,omitempty"`
		JiraAccountId *string                `json:"jira_account_id,omitempty"`
		ProjectId     *string                `json:"project_id,omitempty"`
		TemplateId    *uuid.UUID             `json:"template_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"fields", "issue_type_id", "jira_account_id", "project_id", "template_id"})
	} else {
		return err
	}
	o.Fields = all.Fields
	o.IssueTypeId = all.IssueTypeId
	o.JiraAccountId = all.JiraAccountId
	o.ProjectId = all.ProjectId
	o.TemplateId = all.TemplateId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
