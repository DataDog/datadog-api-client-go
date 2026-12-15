// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// CaseAttributes Work item resource attributes
type CaseAttributes struct {
	// Timestamp of when the work item was archived
	ArchivedAt datadog.NullableTime `json:"archived_at,omitempty"`
	// Identifier of the agent assigned to the work item. Omitted when no agent is assigned.
	AssignedAgentId *string `json:"assigned_agent_id,omitempty"`
	// Key-value pairs of work item attributes. Each key maps to an array of string values, used for flexible metadata such as labels or tags.
	Attributes map[string][]string `json:"attributes,omitempty"`
	// Timestamp of when the work item was closed
	ClosedAt datadog.NullableTime `json:"closed_at,omitempty"`
	// Timestamp of when the work item was created
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// How the work item was created, for example `MANUAL` or `MCP_DATADOG`.
	CreationSource *string `json:"creation_source,omitempty"`
	// Work item custom attributes
	CustomAttributes map[string]CustomAttributeValue `json:"custom_attributes,omitempty"`
	// Description
	Description *string `json:"description,omitempty"`
	// Due date of the work item in `YYYY-MM-DD` format. Omitted when no due date is set.
	DueDate *string `json:"due_date,omitempty"`
	// Identifier of the incident linked to the work item. Omitted when no incident is linked.
	IncidentId *string `json:"incident_id,omitempty"`
	// Insights attached to the work item.
	Insights []CaseInsight `json:"insights,omitempty"`
	// Jira issue attached to work item
	JiraIssue NullableJiraIssue `json:"jira_issue,omitempty"`
	// Key
	Key *string `json:"key,omitempty"`
	// Linear issue attached to work item.
	LinearIssue NullableLinearIssue `json:"linear_issue,omitempty"`
	// Merge status of the work item, for example `NOT_MERGED`.
	MergeStatus *string `json:"merge_status,omitempty"`
	// Timestamp of when the work item was last modified
	ModifiedAt datadog.NullableTime `json:"modified_at,omitempty"`
	// Work item priority
	Priority *CasePriority `json:"priority,omitempty"`
	// Deprecated numeric identifier of the work item, as a string.
	PublicId *string `json:"public_id,omitempty"`
	// Reason a security work item was resolved. Only returned for security work items that have a resolution reason.
	SecurityResolvedReason *string `json:"security_resolved_reason,omitempty"`
	// ServiceNow ticket attached to work item
	ServiceNowTicket NullableServiceNowTicket `json:"service_now_ticket,omitempty"`
	// ServiceNow ticket attached to work item
	ServicenowTicket NullableServiceNowTicket `json:"servicenow_ticket,omitempty"`
	// Deprecated way of representing the work item status, which only supports OPEN, IN_PROGRESS, and CLOSED statuses. Use `status_name` instead.
	// Deprecated
	Status *CaseStatus `json:"status,omitempty"`
	// Status group of the work item.
	StatusGroup *CaseStatusGroup `json:"status_group,omitempty"`
	// Status of the work item. Must be one of the existing statuses for the work item's type.
	StatusName *string `json:"status_name,omitempty"`
	// Title
	Title *string `json:"title,omitempty"`
	// Work item type
	// Deprecated
	Type *CaseType `json:"type,omitempty"`
	// Work item type UUID
	TypeId *string `json:"type_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCaseAttributes instantiates a new CaseAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCaseAttributes() *CaseAttributes {
	this := CaseAttributes{}
	var priority CasePriority = CASEPRIORITY_NOT_DEFINED
	this.Priority = &priority
	return &this
}

// NewCaseAttributesWithDefaults instantiates a new CaseAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCaseAttributesWithDefaults() *CaseAttributes {
	this := CaseAttributes{}
	var priority CasePriority = CASEPRIORITY_NOT_DEFINED
	this.Priority = &priority
	return &this
}

// GetArchivedAt returns the ArchivedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetArchivedAt() time.Time {
	if o == nil || o.ArchivedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ArchivedAt.Get()
}

// GetArchivedAtOk returns a tuple with the ArchivedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetArchivedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ArchivedAt.Get(), o.ArchivedAt.IsSet()
}

// HasArchivedAt returns a boolean if a field has been set.
func (o *CaseAttributes) HasArchivedAt() bool {
	return o != nil && o.ArchivedAt.IsSet()
}

// SetArchivedAt gets a reference to the given datadog.NullableTime and assigns it to the ArchivedAt field.
func (o *CaseAttributes) SetArchivedAt(v time.Time) {
	o.ArchivedAt.Set(&v)
}

// SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil.
func (o *CaseAttributes) SetArchivedAtNil() {
	o.ArchivedAt.Set(nil)
}

// UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil.
func (o *CaseAttributes) UnsetArchivedAt() {
	o.ArchivedAt.Unset()
}

// GetAssignedAgentId returns the AssignedAgentId field value if set, zero value otherwise.
func (o *CaseAttributes) GetAssignedAgentId() string {
	if o == nil || o.AssignedAgentId == nil {
		var ret string
		return ret
	}
	return *o.AssignedAgentId
}

// GetAssignedAgentIdOk returns a tuple with the AssignedAgentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetAssignedAgentIdOk() (*string, bool) {
	if o == nil || o.AssignedAgentId == nil {
		return nil, false
	}
	return o.AssignedAgentId, true
}

// HasAssignedAgentId returns a boolean if a field has been set.
func (o *CaseAttributes) HasAssignedAgentId() bool {
	return o != nil && o.AssignedAgentId != nil
}

// SetAssignedAgentId gets a reference to the given string and assigns it to the AssignedAgentId field.
func (o *CaseAttributes) SetAssignedAgentId(v string) {
	o.AssignedAgentId = &v
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *CaseAttributes) GetAttributes() map[string][]string {
	if o == nil || o.Attributes == nil {
		var ret map[string][]string
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetAttributesOk() (*map[string][]string, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *CaseAttributes) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given map[string][]string and assigns it to the Attributes field.
func (o *CaseAttributes) SetAttributes(v map[string][]string) {
	o.Attributes = v
}

// GetClosedAt returns the ClosedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetClosedAt() time.Time {
	if o == nil || o.ClosedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ClosedAt.Get()
}

// GetClosedAtOk returns a tuple with the ClosedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetClosedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ClosedAt.Get(), o.ClosedAt.IsSet()
}

// HasClosedAt returns a boolean if a field has been set.
func (o *CaseAttributes) HasClosedAt() bool {
	return o != nil && o.ClosedAt.IsSet()
}

// SetClosedAt gets a reference to the given datadog.NullableTime and assigns it to the ClosedAt field.
func (o *CaseAttributes) SetClosedAt(v time.Time) {
	o.ClosedAt.Set(&v)
}

// SetClosedAtNil sets the value for ClosedAt to be an explicit nil.
func (o *CaseAttributes) SetClosedAtNil() {
	o.ClosedAt.Set(nil)
}

// UnsetClosedAt ensures that no value is present for ClosedAt, not even an explicit nil.
func (o *CaseAttributes) UnsetClosedAt() {
	o.ClosedAt.Unset()
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *CaseAttributes) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *CaseAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *CaseAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetCreationSource returns the CreationSource field value if set, zero value otherwise.
func (o *CaseAttributes) GetCreationSource() string {
	if o == nil || o.CreationSource == nil {
		var ret string
		return ret
	}
	return *o.CreationSource
}

// GetCreationSourceOk returns a tuple with the CreationSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetCreationSourceOk() (*string, bool) {
	if o == nil || o.CreationSource == nil {
		return nil, false
	}
	return o.CreationSource, true
}

// HasCreationSource returns a boolean if a field has been set.
func (o *CaseAttributes) HasCreationSource() bool {
	return o != nil && o.CreationSource != nil
}

// SetCreationSource gets a reference to the given string and assigns it to the CreationSource field.
func (o *CaseAttributes) SetCreationSource(v string) {
	o.CreationSource = &v
}

// GetCustomAttributes returns the CustomAttributes field value if set, zero value otherwise.
func (o *CaseAttributes) GetCustomAttributes() map[string]CustomAttributeValue {
	if o == nil || o.CustomAttributes == nil {
		var ret map[string]CustomAttributeValue
		return ret
	}
	return o.CustomAttributes
}

// GetCustomAttributesOk returns a tuple with the CustomAttributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetCustomAttributesOk() (*map[string]CustomAttributeValue, bool) {
	if o == nil || o.CustomAttributes == nil {
		return nil, false
	}
	return &o.CustomAttributes, true
}

// HasCustomAttributes returns a boolean if a field has been set.
func (o *CaseAttributes) HasCustomAttributes() bool {
	return o != nil && o.CustomAttributes != nil
}

// SetCustomAttributes gets a reference to the given map[string]CustomAttributeValue and assigns it to the CustomAttributes field.
func (o *CaseAttributes) SetCustomAttributes(v map[string]CustomAttributeValue) {
	o.CustomAttributes = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CaseAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CaseAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CaseAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetDueDate returns the DueDate field value if set, zero value otherwise.
func (o *CaseAttributes) GetDueDate() string {
	if o == nil || o.DueDate == nil {
		var ret string
		return ret
	}
	return *o.DueDate
}

// GetDueDateOk returns a tuple with the DueDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetDueDateOk() (*string, bool) {
	if o == nil || o.DueDate == nil {
		return nil, false
	}
	return o.DueDate, true
}

// HasDueDate returns a boolean if a field has been set.
func (o *CaseAttributes) HasDueDate() bool {
	return o != nil && o.DueDate != nil
}

// SetDueDate gets a reference to the given string and assigns it to the DueDate field.
func (o *CaseAttributes) SetDueDate(v string) {
	o.DueDate = &v
}

// GetIncidentId returns the IncidentId field value if set, zero value otherwise.
func (o *CaseAttributes) GetIncidentId() string {
	if o == nil || o.IncidentId == nil {
		var ret string
		return ret
	}
	return *o.IncidentId
}

// GetIncidentIdOk returns a tuple with the IncidentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetIncidentIdOk() (*string, bool) {
	if o == nil || o.IncidentId == nil {
		return nil, false
	}
	return o.IncidentId, true
}

// HasIncidentId returns a boolean if a field has been set.
func (o *CaseAttributes) HasIncidentId() bool {
	return o != nil && o.IncidentId != nil
}

// SetIncidentId gets a reference to the given string and assigns it to the IncidentId field.
func (o *CaseAttributes) SetIncidentId(v string) {
	o.IncidentId = &v
}

// GetInsights returns the Insights field value if set, zero value otherwise.
func (o *CaseAttributes) GetInsights() []CaseInsight {
	if o == nil || o.Insights == nil {
		var ret []CaseInsight
		return ret
	}
	return o.Insights
}

// GetInsightsOk returns a tuple with the Insights field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetInsightsOk() (*[]CaseInsight, bool) {
	if o == nil || o.Insights == nil {
		return nil, false
	}
	return &o.Insights, true
}

// HasInsights returns a boolean if a field has been set.
func (o *CaseAttributes) HasInsights() bool {
	return o != nil && o.Insights != nil
}

// SetInsights gets a reference to the given []CaseInsight and assigns it to the Insights field.
func (o *CaseAttributes) SetInsights(v []CaseInsight) {
	o.Insights = v
}

// GetJiraIssue returns the JiraIssue field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetJiraIssue() JiraIssue {
	if o == nil || o.JiraIssue.Get() == nil {
		var ret JiraIssue
		return ret
	}
	return *o.JiraIssue.Get()
}

// GetJiraIssueOk returns a tuple with the JiraIssue field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetJiraIssueOk() (*JiraIssue, bool) {
	if o == nil {
		return nil, false
	}
	return o.JiraIssue.Get(), o.JiraIssue.IsSet()
}

// HasJiraIssue returns a boolean if a field has been set.
func (o *CaseAttributes) HasJiraIssue() bool {
	return o != nil && o.JiraIssue.IsSet()
}

// SetJiraIssue gets a reference to the given NullableJiraIssue and assigns it to the JiraIssue field.
func (o *CaseAttributes) SetJiraIssue(v JiraIssue) {
	o.JiraIssue.Set(&v)
}

// SetJiraIssueNil sets the value for JiraIssue to be an explicit nil.
func (o *CaseAttributes) SetJiraIssueNil() {
	o.JiraIssue.Set(nil)
}

// UnsetJiraIssue ensures that no value is present for JiraIssue, not even an explicit nil.
func (o *CaseAttributes) UnsetJiraIssue() {
	o.JiraIssue.Unset()
}

// GetKey returns the Key field value if set, zero value otherwise.
func (o *CaseAttributes) GetKey() string {
	if o == nil || o.Key == nil {
		var ret string
		return ret
	}
	return *o.Key
}

// GetKeyOk returns a tuple with the Key field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetKeyOk() (*string, bool) {
	if o == nil || o.Key == nil {
		return nil, false
	}
	return o.Key, true
}

// HasKey returns a boolean if a field has been set.
func (o *CaseAttributes) HasKey() bool {
	return o != nil && o.Key != nil
}

// SetKey gets a reference to the given string and assigns it to the Key field.
func (o *CaseAttributes) SetKey(v string) {
	o.Key = &v
}

// GetLinearIssue returns the LinearIssue field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetLinearIssue() LinearIssue {
	if o == nil || o.LinearIssue.Get() == nil {
		var ret LinearIssue
		return ret
	}
	return *o.LinearIssue.Get()
}

// GetLinearIssueOk returns a tuple with the LinearIssue field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetLinearIssueOk() (*LinearIssue, bool) {
	if o == nil {
		return nil, false
	}
	return o.LinearIssue.Get(), o.LinearIssue.IsSet()
}

// HasLinearIssue returns a boolean if a field has been set.
func (o *CaseAttributes) HasLinearIssue() bool {
	return o != nil && o.LinearIssue.IsSet()
}

// SetLinearIssue gets a reference to the given NullableLinearIssue and assigns it to the LinearIssue field.
func (o *CaseAttributes) SetLinearIssue(v LinearIssue) {
	o.LinearIssue.Set(&v)
}

// SetLinearIssueNil sets the value for LinearIssue to be an explicit nil.
func (o *CaseAttributes) SetLinearIssueNil() {
	o.LinearIssue.Set(nil)
}

// UnsetLinearIssue ensures that no value is present for LinearIssue, not even an explicit nil.
func (o *CaseAttributes) UnsetLinearIssue() {
	o.LinearIssue.Unset()
}

// GetMergeStatus returns the MergeStatus field value if set, zero value otherwise.
func (o *CaseAttributes) GetMergeStatus() string {
	if o == nil || o.MergeStatus == nil {
		var ret string
		return ret
	}
	return *o.MergeStatus
}

// GetMergeStatusOk returns a tuple with the MergeStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetMergeStatusOk() (*string, bool) {
	if o == nil || o.MergeStatus == nil {
		return nil, false
	}
	return o.MergeStatus, true
}

// HasMergeStatus returns a boolean if a field has been set.
func (o *CaseAttributes) HasMergeStatus() bool {
	return o != nil && o.MergeStatus != nil
}

// SetMergeStatus gets a reference to the given string and assigns it to the MergeStatus field.
func (o *CaseAttributes) SetMergeStatus(v string) {
	o.MergeStatus = &v
}

// GetModifiedAt returns the ModifiedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetModifiedAt() time.Time {
	if o == nil || o.ModifiedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ModifiedAt.Get()
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModifiedAt.Get(), o.ModifiedAt.IsSet()
}

// HasModifiedAt returns a boolean if a field has been set.
func (o *CaseAttributes) HasModifiedAt() bool {
	return o != nil && o.ModifiedAt.IsSet()
}

// SetModifiedAt gets a reference to the given datadog.NullableTime and assigns it to the ModifiedAt field.
func (o *CaseAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt.Set(&v)
}

// SetModifiedAtNil sets the value for ModifiedAt to be an explicit nil.
func (o *CaseAttributes) SetModifiedAtNil() {
	o.ModifiedAt.Set(nil)
}

// UnsetModifiedAt ensures that no value is present for ModifiedAt, not even an explicit nil.
func (o *CaseAttributes) UnsetModifiedAt() {
	o.ModifiedAt.Unset()
}

// GetPriority returns the Priority field value if set, zero value otherwise.
func (o *CaseAttributes) GetPriority() CasePriority {
	if o == nil || o.Priority == nil {
		var ret CasePriority
		return ret
	}
	return *o.Priority
}

// GetPriorityOk returns a tuple with the Priority field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetPriorityOk() (*CasePriority, bool) {
	if o == nil || o.Priority == nil {
		return nil, false
	}
	return o.Priority, true
}

// HasPriority returns a boolean if a field has been set.
func (o *CaseAttributes) HasPriority() bool {
	return o != nil && o.Priority != nil
}

// SetPriority gets a reference to the given CasePriority and assigns it to the Priority field.
func (o *CaseAttributes) SetPriority(v CasePriority) {
	o.Priority = &v
}

// GetPublicId returns the PublicId field value if set, zero value otherwise.
func (o *CaseAttributes) GetPublicId() string {
	if o == nil || o.PublicId == nil {
		var ret string
		return ret
	}
	return *o.PublicId
}

// GetPublicIdOk returns a tuple with the PublicId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetPublicIdOk() (*string, bool) {
	if o == nil || o.PublicId == nil {
		return nil, false
	}
	return o.PublicId, true
}

// HasPublicId returns a boolean if a field has been set.
func (o *CaseAttributes) HasPublicId() bool {
	return o != nil && o.PublicId != nil
}

// SetPublicId gets a reference to the given string and assigns it to the PublicId field.
func (o *CaseAttributes) SetPublicId(v string) {
	o.PublicId = &v
}

// GetSecurityResolvedReason returns the SecurityResolvedReason field value if set, zero value otherwise.
func (o *CaseAttributes) GetSecurityResolvedReason() string {
	if o == nil || o.SecurityResolvedReason == nil {
		var ret string
		return ret
	}
	return *o.SecurityResolvedReason
}

// GetSecurityResolvedReasonOk returns a tuple with the SecurityResolvedReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetSecurityResolvedReasonOk() (*string, bool) {
	if o == nil || o.SecurityResolvedReason == nil {
		return nil, false
	}
	return o.SecurityResolvedReason, true
}

// HasSecurityResolvedReason returns a boolean if a field has been set.
func (o *CaseAttributes) HasSecurityResolvedReason() bool {
	return o != nil && o.SecurityResolvedReason != nil
}

// SetSecurityResolvedReason gets a reference to the given string and assigns it to the SecurityResolvedReason field.
func (o *CaseAttributes) SetSecurityResolvedReason(v string) {
	o.SecurityResolvedReason = &v
}

// GetServiceNowTicket returns the ServiceNowTicket field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetServiceNowTicket() ServiceNowTicket {
	if o == nil || o.ServiceNowTicket.Get() == nil {
		var ret ServiceNowTicket
		return ret
	}
	return *o.ServiceNowTicket.Get()
}

// GetServiceNowTicketOk returns a tuple with the ServiceNowTicket field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetServiceNowTicketOk() (*ServiceNowTicket, bool) {
	if o == nil {
		return nil, false
	}
	return o.ServiceNowTicket.Get(), o.ServiceNowTicket.IsSet()
}

// HasServiceNowTicket returns a boolean if a field has been set.
func (o *CaseAttributes) HasServiceNowTicket() bool {
	return o != nil && o.ServiceNowTicket.IsSet()
}

// SetServiceNowTicket gets a reference to the given NullableServiceNowTicket and assigns it to the ServiceNowTicket field.
func (o *CaseAttributes) SetServiceNowTicket(v ServiceNowTicket) {
	o.ServiceNowTicket.Set(&v)
}

// SetServiceNowTicketNil sets the value for ServiceNowTicket to be an explicit nil.
func (o *CaseAttributes) SetServiceNowTicketNil() {
	o.ServiceNowTicket.Set(nil)
}

// UnsetServiceNowTicket ensures that no value is present for ServiceNowTicket, not even an explicit nil.
func (o *CaseAttributes) UnsetServiceNowTicket() {
	o.ServiceNowTicket.Unset()
}

// GetServicenowTicket returns the ServicenowTicket field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CaseAttributes) GetServicenowTicket() ServiceNowTicket {
	if o == nil || o.ServicenowTicket.Get() == nil {
		var ret ServiceNowTicket
		return ret
	}
	return *o.ServicenowTicket.Get()
}

// GetServicenowTicketOk returns a tuple with the ServicenowTicket field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CaseAttributes) GetServicenowTicketOk() (*ServiceNowTicket, bool) {
	if o == nil {
		return nil, false
	}
	return o.ServicenowTicket.Get(), o.ServicenowTicket.IsSet()
}

// HasServicenowTicket returns a boolean if a field has been set.
func (o *CaseAttributes) HasServicenowTicket() bool {
	return o != nil && o.ServicenowTicket.IsSet()
}

// SetServicenowTicket gets a reference to the given NullableServiceNowTicket and assigns it to the ServicenowTicket field.
func (o *CaseAttributes) SetServicenowTicket(v ServiceNowTicket) {
	o.ServicenowTicket.Set(&v)
}

// SetServicenowTicketNil sets the value for ServicenowTicket to be an explicit nil.
func (o *CaseAttributes) SetServicenowTicketNil() {
	o.ServicenowTicket.Set(nil)
}

// UnsetServicenowTicket ensures that no value is present for ServicenowTicket, not even an explicit nil.
func (o *CaseAttributes) UnsetServicenowTicket() {
	o.ServicenowTicket.Unset()
}

// GetStatus returns the Status field value if set, zero value otherwise.
// Deprecated
func (o *CaseAttributes) GetStatus() CaseStatus {
	if o == nil || o.Status == nil {
		var ret CaseStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *CaseAttributes) GetStatusOk() (*CaseStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *CaseAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given CaseStatus and assigns it to the Status field.
// Deprecated
func (o *CaseAttributes) SetStatus(v CaseStatus) {
	o.Status = &v
}

// GetStatusGroup returns the StatusGroup field value if set, zero value otherwise.
func (o *CaseAttributes) GetStatusGroup() CaseStatusGroup {
	if o == nil || o.StatusGroup == nil {
		var ret CaseStatusGroup
		return ret
	}
	return *o.StatusGroup
}

// GetStatusGroupOk returns a tuple with the StatusGroup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetStatusGroupOk() (*CaseStatusGroup, bool) {
	if o == nil || o.StatusGroup == nil {
		return nil, false
	}
	return o.StatusGroup, true
}

// HasStatusGroup returns a boolean if a field has been set.
func (o *CaseAttributes) HasStatusGroup() bool {
	return o != nil && o.StatusGroup != nil
}

// SetStatusGroup gets a reference to the given CaseStatusGroup and assigns it to the StatusGroup field.
func (o *CaseAttributes) SetStatusGroup(v CaseStatusGroup) {
	o.StatusGroup = &v
}

// GetStatusName returns the StatusName field value if set, zero value otherwise.
func (o *CaseAttributes) GetStatusName() string {
	if o == nil || o.StatusName == nil {
		var ret string
		return ret
	}
	return *o.StatusName
}

// GetStatusNameOk returns a tuple with the StatusName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetStatusNameOk() (*string, bool) {
	if o == nil || o.StatusName == nil {
		return nil, false
	}
	return o.StatusName, true
}

// HasStatusName returns a boolean if a field has been set.
func (o *CaseAttributes) HasStatusName() bool {
	return o != nil && o.StatusName != nil
}

// SetStatusName gets a reference to the given string and assigns it to the StatusName field.
func (o *CaseAttributes) SetStatusName(v string) {
	o.StatusName = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *CaseAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *CaseAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *CaseAttributes) SetTitle(v string) {
	o.Title = &v
}

// GetType returns the Type field value if set, zero value otherwise.
// Deprecated
func (o *CaseAttributes) GetType() CaseType {
	if o == nil || o.Type == nil {
		var ret CaseType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *CaseAttributes) GetTypeOk() (*CaseType, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *CaseAttributes) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given CaseType and assigns it to the Type field.
// Deprecated
func (o *CaseAttributes) SetType(v CaseType) {
	o.Type = &v
}

// GetTypeId returns the TypeId field value if set, zero value otherwise.
func (o *CaseAttributes) GetTypeId() string {
	if o == nil || o.TypeId == nil {
		var ret string
		return ret
	}
	return *o.TypeId
}

// GetTypeIdOk returns a tuple with the TypeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseAttributes) GetTypeIdOk() (*string, bool) {
	if o == nil || o.TypeId == nil {
		return nil, false
	}
	return o.TypeId, true
}

// HasTypeId returns a boolean if a field has been set.
func (o *CaseAttributes) HasTypeId() bool {
	return o != nil && o.TypeId != nil
}

// SetTypeId gets a reference to the given string and assigns it to the TypeId field.
func (o *CaseAttributes) SetTypeId(v string) {
	o.TypeId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CaseAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ArchivedAt.IsSet() {
		toSerialize["archived_at"] = o.ArchivedAt.Get()
	}
	if o.AssignedAgentId != nil {
		toSerialize["assigned_agent_id"] = o.AssignedAgentId
	}
	if o.Attributes != nil {
		toSerialize["attributes"] = o.Attributes
	}
	if o.ClosedAt.IsSet() {
		toSerialize["closed_at"] = o.ClosedAt.Get()
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.CreationSource != nil {
		toSerialize["creation_source"] = o.CreationSource
	}
	if o.CustomAttributes != nil {
		toSerialize["custom_attributes"] = o.CustomAttributes
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.DueDate != nil {
		toSerialize["due_date"] = o.DueDate
	}
	if o.IncidentId != nil {
		toSerialize["incident_id"] = o.IncidentId
	}
	if o.Insights != nil {
		toSerialize["insights"] = o.Insights
	}
	if o.JiraIssue.IsSet() {
		toSerialize["jira_issue"] = o.JiraIssue.Get()
	}
	if o.Key != nil {
		toSerialize["key"] = o.Key
	}
	if o.LinearIssue.IsSet() {
		toSerialize["linear_issue"] = o.LinearIssue.Get()
	}
	if o.MergeStatus != nil {
		toSerialize["merge_status"] = o.MergeStatus
	}
	if o.ModifiedAt.IsSet() {
		toSerialize["modified_at"] = o.ModifiedAt.Get()
	}
	if o.Priority != nil {
		toSerialize["priority"] = o.Priority
	}
	if o.PublicId != nil {
		toSerialize["public_id"] = o.PublicId
	}
	if o.SecurityResolvedReason != nil {
		toSerialize["security_resolved_reason"] = o.SecurityResolvedReason
	}
	if o.ServiceNowTicket.IsSet() {
		toSerialize["service_now_ticket"] = o.ServiceNowTicket.Get()
	}
	if o.ServicenowTicket.IsSet() {
		toSerialize["servicenow_ticket"] = o.ServicenowTicket.Get()
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.StatusGroup != nil {
		toSerialize["status_group"] = o.StatusGroup
	}
	if o.StatusName != nil {
		toSerialize["status_name"] = o.StatusName
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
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
func (o *CaseAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ArchivedAt             datadog.NullableTime            `json:"archived_at,omitempty"`
		AssignedAgentId        *string                         `json:"assigned_agent_id,omitempty"`
		Attributes             map[string][]string             `json:"attributes,omitempty"`
		ClosedAt               datadog.NullableTime            `json:"closed_at,omitempty"`
		CreatedAt              *time.Time                      `json:"created_at,omitempty"`
		CreationSource         *string                         `json:"creation_source,omitempty"`
		CustomAttributes       map[string]CustomAttributeValue `json:"custom_attributes,omitempty"`
		Description            *string                         `json:"description,omitempty"`
		DueDate                *string                         `json:"due_date,omitempty"`
		IncidentId             *string                         `json:"incident_id,omitempty"`
		Insights               []CaseInsight                   `json:"insights,omitempty"`
		JiraIssue              NullableJiraIssue               `json:"jira_issue,omitempty"`
		Key                    *string                         `json:"key,omitempty"`
		LinearIssue            NullableLinearIssue             `json:"linear_issue,omitempty"`
		MergeStatus            *string                         `json:"merge_status,omitempty"`
		ModifiedAt             datadog.NullableTime            `json:"modified_at,omitempty"`
		Priority               *CasePriority                   `json:"priority,omitempty"`
		PublicId               *string                         `json:"public_id,omitempty"`
		SecurityResolvedReason *string                         `json:"security_resolved_reason,omitempty"`
		ServiceNowTicket       NullableServiceNowTicket        `json:"service_now_ticket,omitempty"`
		ServicenowTicket       NullableServiceNowTicket        `json:"servicenow_ticket,omitempty"`
		Status                 *CaseStatus                     `json:"status,omitempty"`
		StatusGroup            *CaseStatusGroup                `json:"status_group,omitempty"`
		StatusName             *string                         `json:"status_name,omitempty"`
		Title                  *string                         `json:"title,omitempty"`
		Type                   *CaseType                       `json:"type,omitempty"`
		TypeId                 *string                         `json:"type_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"archived_at", "assigned_agent_id", "attributes", "closed_at", "created_at", "creation_source", "custom_attributes", "description", "due_date", "incident_id", "insights", "jira_issue", "key", "linear_issue", "merge_status", "modified_at", "priority", "public_id", "security_resolved_reason", "service_now_ticket", "servicenow_ticket", "status", "status_group", "status_name", "title", "type", "type_id"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ArchivedAt = all.ArchivedAt
	o.AssignedAgentId = all.AssignedAgentId
	o.Attributes = all.Attributes
	o.ClosedAt = all.ClosedAt
	o.CreatedAt = all.CreatedAt
	o.CreationSource = all.CreationSource
	o.CustomAttributes = all.CustomAttributes
	o.Description = all.Description
	o.DueDate = all.DueDate
	o.IncidentId = all.IncidentId
	o.Insights = all.Insights
	o.JiraIssue = all.JiraIssue
	o.Key = all.Key
	o.LinearIssue = all.LinearIssue
	o.MergeStatus = all.MergeStatus
	o.ModifiedAt = all.ModifiedAt
	if all.Priority != nil && !all.Priority.IsValid() {
		hasInvalidField = true
	} else {
		o.Priority = all.Priority
	}
	o.PublicId = all.PublicId
	o.SecurityResolvedReason = all.SecurityResolvedReason
	o.ServiceNowTicket = all.ServiceNowTicket
	o.ServicenowTicket = all.ServicenowTicket
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	if all.StatusGroup != nil && !all.StatusGroup.IsValid() {
		hasInvalidField = true
	} else {
		o.StatusGroup = all.StatusGroup
	}
	o.StatusName = all.StatusName
	o.Title = all.Title
	if all.Type != nil && !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = all.Type
	}
	o.TypeId = all.TypeId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
