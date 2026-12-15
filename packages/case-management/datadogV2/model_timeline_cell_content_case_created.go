// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellContentCaseCreated The content of a `CASE_CREATED` timeline cell, with the initial fields of the work item.
type TimelineCellContentCaseCreated struct {
	// The UUID of the user the work item was assigned to at creation.
	Assignee *string `json:"assignee,omitempty"`
	// Key-value pairs of work item attributes. Each key maps to an array of string values, used for flexible metadata such as labels or tags.
	Attributes map[string][]string `json:"attributes,omitempty"`
	// The key of the work item.
	CaseKey string `json:"case_key"`
	// The ID of the investigation notebook linked at creation.
	NotebookId *int64 `json:"notebook_id,omitempty"`
	// The priority of the work item at creation.
	Priority *string `json:"priority,omitempty"`
	// The ID of the work item this one was split from.
	SplitFromCaseId *string `json:"split_from_case_id,omitempty"`
	// The reason the work item was split from another.
	SplitReason *string `json:"split_reason,omitempty"`
	// The status of the work item at creation.
	StatusName *string `json:"status_name,omitempty"`
	// The title of the work item at creation.
	Title *string `json:"title,omitempty"`
	// The work item type at creation.
	Type *string `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentCaseCreated instantiates a new TimelineCellContentCaseCreated object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentCaseCreated(caseKey string) *TimelineCellContentCaseCreated {
	this := TimelineCellContentCaseCreated{}
	this.CaseKey = caseKey
	return &this
}

// NewTimelineCellContentCaseCreatedWithDefaults instantiates a new TimelineCellContentCaseCreated object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentCaseCreatedWithDefaults() *TimelineCellContentCaseCreated {
	this := TimelineCellContentCaseCreated{}
	return &this
}

// GetAssignee returns the Assignee field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetAssignee() string {
	if o == nil || o.Assignee == nil {
		var ret string
		return ret
	}
	return *o.Assignee
}

// GetAssigneeOk returns a tuple with the Assignee field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetAssigneeOk() (*string, bool) {
	if o == nil || o.Assignee == nil {
		return nil, false
	}
	return o.Assignee, true
}

// HasAssignee returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasAssignee() bool {
	return o != nil && o.Assignee != nil
}

// SetAssignee gets a reference to the given string and assigns it to the Assignee field.
func (o *TimelineCellContentCaseCreated) SetAssignee(v string) {
	o.Assignee = &v
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetAttributes() map[string][]string {
	if o == nil || o.Attributes == nil {
		var ret map[string][]string
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetAttributesOk() (*map[string][]string, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given map[string][]string and assigns it to the Attributes field.
func (o *TimelineCellContentCaseCreated) SetAttributes(v map[string][]string) {
	o.Attributes = v
}

// GetCaseKey returns the CaseKey field value.
func (o *TimelineCellContentCaseCreated) GetCaseKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CaseKey
}

// GetCaseKeyOk returns a tuple with the CaseKey field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetCaseKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CaseKey, true
}

// SetCaseKey sets field value.
func (o *TimelineCellContentCaseCreated) SetCaseKey(v string) {
	o.CaseKey = v
}

// GetNotebookId returns the NotebookId field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetNotebookId() int64 {
	if o == nil || o.NotebookId == nil {
		var ret int64
		return ret
	}
	return *o.NotebookId
}

// GetNotebookIdOk returns a tuple with the NotebookId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetNotebookIdOk() (*int64, bool) {
	if o == nil || o.NotebookId == nil {
		return nil, false
	}
	return o.NotebookId, true
}

// HasNotebookId returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasNotebookId() bool {
	return o != nil && o.NotebookId != nil
}

// SetNotebookId gets a reference to the given int64 and assigns it to the NotebookId field.
func (o *TimelineCellContentCaseCreated) SetNotebookId(v int64) {
	o.NotebookId = &v
}

// GetPriority returns the Priority field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetPriority() string {
	if o == nil || o.Priority == nil {
		var ret string
		return ret
	}
	return *o.Priority
}

// GetPriorityOk returns a tuple with the Priority field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetPriorityOk() (*string, bool) {
	if o == nil || o.Priority == nil {
		return nil, false
	}
	return o.Priority, true
}

// HasPriority returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasPriority() bool {
	return o != nil && o.Priority != nil
}

// SetPriority gets a reference to the given string and assigns it to the Priority field.
func (o *TimelineCellContentCaseCreated) SetPriority(v string) {
	o.Priority = &v
}

// GetSplitFromCaseId returns the SplitFromCaseId field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetSplitFromCaseId() string {
	if o == nil || o.SplitFromCaseId == nil {
		var ret string
		return ret
	}
	return *o.SplitFromCaseId
}

// GetSplitFromCaseIdOk returns a tuple with the SplitFromCaseId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetSplitFromCaseIdOk() (*string, bool) {
	if o == nil || o.SplitFromCaseId == nil {
		return nil, false
	}
	return o.SplitFromCaseId, true
}

// HasSplitFromCaseId returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasSplitFromCaseId() bool {
	return o != nil && o.SplitFromCaseId != nil
}

// SetSplitFromCaseId gets a reference to the given string and assigns it to the SplitFromCaseId field.
func (o *TimelineCellContentCaseCreated) SetSplitFromCaseId(v string) {
	o.SplitFromCaseId = &v
}

// GetSplitReason returns the SplitReason field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetSplitReason() string {
	if o == nil || o.SplitReason == nil {
		var ret string
		return ret
	}
	return *o.SplitReason
}

// GetSplitReasonOk returns a tuple with the SplitReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetSplitReasonOk() (*string, bool) {
	if o == nil || o.SplitReason == nil {
		return nil, false
	}
	return o.SplitReason, true
}

// HasSplitReason returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasSplitReason() bool {
	return o != nil && o.SplitReason != nil
}

// SetSplitReason gets a reference to the given string and assigns it to the SplitReason field.
func (o *TimelineCellContentCaseCreated) SetSplitReason(v string) {
	o.SplitReason = &v
}

// GetStatusName returns the StatusName field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetStatusName() string {
	if o == nil || o.StatusName == nil {
		var ret string
		return ret
	}
	return *o.StatusName
}

// GetStatusNameOk returns a tuple with the StatusName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetStatusNameOk() (*string, bool) {
	if o == nil || o.StatusName == nil {
		return nil, false
	}
	return o.StatusName, true
}

// HasStatusName returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasStatusName() bool {
	return o != nil && o.StatusName != nil
}

// SetStatusName gets a reference to the given string and assigns it to the StatusName field.
func (o *TimelineCellContentCaseCreated) SetStatusName(v string) {
	o.StatusName = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *TimelineCellContentCaseCreated) SetTitle(v string) {
	o.Title = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *TimelineCellContentCaseCreated) GetType() string {
	if o == nil || o.Type == nil {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCaseCreated) GetTypeOk() (*string, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *TimelineCellContentCaseCreated) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *TimelineCellContentCaseCreated) SetType(v string) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentCaseCreated) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Assignee != nil {
		toSerialize["assignee"] = o.Assignee
	}
	if o.Attributes != nil {
		toSerialize["attributes"] = o.Attributes
	}
	toSerialize["case_key"] = o.CaseKey
	if o.NotebookId != nil {
		toSerialize["notebook_id"] = o.NotebookId
	}
	if o.Priority != nil {
		toSerialize["priority"] = o.Priority
	}
	if o.SplitFromCaseId != nil {
		toSerialize["split_from_case_id"] = o.SplitFromCaseId
	}
	if o.SplitReason != nil {
		toSerialize["split_reason"] = o.SplitReason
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

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentCaseCreated) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Assignee        *string             `json:"assignee,omitempty"`
		Attributes      map[string][]string `json:"attributes,omitempty"`
		CaseKey         *string             `json:"case_key"`
		NotebookId      *int64              `json:"notebook_id,omitempty"`
		Priority        *string             `json:"priority,omitempty"`
		SplitFromCaseId *string             `json:"split_from_case_id,omitempty"`
		SplitReason     *string             `json:"split_reason,omitempty"`
		StatusName      *string             `json:"status_name,omitempty"`
		Title           *string             `json:"title,omitempty"`
		Type            *string             `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CaseKey == nil {
		return fmt.Errorf("required field case_key missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"assignee", "attributes", "case_key", "notebook_id", "priority", "split_from_case_id", "split_reason", "status_name", "title", "type"})
	} else {
		return err
	}
	o.Assignee = all.Assignee
	o.Attributes = all.Attributes
	o.CaseKey = *all.CaseKey
	o.NotebookId = all.NotebookId
	o.Priority = all.Priority
	o.SplitFromCaseId = all.SplitFromCaseId
	o.SplitReason = all.SplitReason
	o.StatusName = all.StatusName
	o.Title = all.Title
	o.Type = all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
