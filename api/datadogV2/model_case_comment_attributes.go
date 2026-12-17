// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CaseCommentAttributes Work item comment attributes
type CaseCommentAttributes struct {
	// Client-specific key-value metadata to store on the created timeline cell.
	ActionMetadata map[string]interface{} `json:"action_metadata,omitempty"`
	// UUIDs of attachments to link to the comment. The attachments must already be uploaded to the work item.
	AttachmentIds []string `json:"attachment_ids,omitempty"`
	// The comment message. Supports Markdown formatting. The maximum length is 20,000 characters.
	Comment string `json:"comment"`
	// UUIDs of users mentioned in the comment.
	MentionedUsersUuids []string `json:"mentioned_users_uuids,omitempty"`
	// The UUID of the root timeline cell to reply to. Omit to post a top-level comment. If the target cell's `can_reply` value is `false`, the request returns a `400` error.
	ParentCellId *string `json:"parent_cell_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCaseCommentAttributes instantiates a new CaseCommentAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCaseCommentAttributes(comment string) *CaseCommentAttributes {
	this := CaseCommentAttributes{}
	this.Comment = comment
	return &this
}

// NewCaseCommentAttributesWithDefaults instantiates a new CaseCommentAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCaseCommentAttributesWithDefaults() *CaseCommentAttributes {
	this := CaseCommentAttributes{}
	return &this
}

// GetActionMetadata returns the ActionMetadata field value if set, zero value otherwise.
func (o *CaseCommentAttributes) GetActionMetadata() map[string]interface{} {
	if o == nil || o.ActionMetadata == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.ActionMetadata
}

// GetActionMetadataOk returns a tuple with the ActionMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseCommentAttributes) GetActionMetadataOk() (*map[string]interface{}, bool) {
	if o == nil || o.ActionMetadata == nil {
		return nil, false
	}
	return &o.ActionMetadata, true
}

// HasActionMetadata returns a boolean if a field has been set.
func (o *CaseCommentAttributes) HasActionMetadata() bool {
	return o != nil && o.ActionMetadata != nil
}

// SetActionMetadata gets a reference to the given map[string]interface{} and assigns it to the ActionMetadata field.
func (o *CaseCommentAttributes) SetActionMetadata(v map[string]interface{}) {
	o.ActionMetadata = v
}

// GetAttachmentIds returns the AttachmentIds field value if set, zero value otherwise.
func (o *CaseCommentAttributes) GetAttachmentIds() []string {
	if o == nil || o.AttachmentIds == nil {
		var ret []string
		return ret
	}
	return o.AttachmentIds
}

// GetAttachmentIdsOk returns a tuple with the AttachmentIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseCommentAttributes) GetAttachmentIdsOk() (*[]string, bool) {
	if o == nil || o.AttachmentIds == nil {
		return nil, false
	}
	return &o.AttachmentIds, true
}

// HasAttachmentIds returns a boolean if a field has been set.
func (o *CaseCommentAttributes) HasAttachmentIds() bool {
	return o != nil && o.AttachmentIds != nil
}

// SetAttachmentIds gets a reference to the given []string and assigns it to the AttachmentIds field.
func (o *CaseCommentAttributes) SetAttachmentIds(v []string) {
	o.AttachmentIds = v
}

// GetComment returns the Comment field value.
func (o *CaseCommentAttributes) GetComment() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Comment
}

// GetCommentOk returns a tuple with the Comment field value
// and a boolean to check if the value has been set.
func (o *CaseCommentAttributes) GetCommentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Comment, true
}

// SetComment sets field value.
func (o *CaseCommentAttributes) SetComment(v string) {
	o.Comment = v
}

// GetMentionedUsersUuids returns the MentionedUsersUuids field value if set, zero value otherwise.
func (o *CaseCommentAttributes) GetMentionedUsersUuids() []string {
	if o == nil || o.MentionedUsersUuids == nil {
		var ret []string
		return ret
	}
	return o.MentionedUsersUuids
}

// GetMentionedUsersUuidsOk returns a tuple with the MentionedUsersUuids field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseCommentAttributes) GetMentionedUsersUuidsOk() (*[]string, bool) {
	if o == nil || o.MentionedUsersUuids == nil {
		return nil, false
	}
	return &o.MentionedUsersUuids, true
}

// HasMentionedUsersUuids returns a boolean if a field has been set.
func (o *CaseCommentAttributes) HasMentionedUsersUuids() bool {
	return o != nil && o.MentionedUsersUuids != nil
}

// SetMentionedUsersUuids gets a reference to the given []string and assigns it to the MentionedUsersUuids field.
func (o *CaseCommentAttributes) SetMentionedUsersUuids(v []string) {
	o.MentionedUsersUuids = v
}

// GetParentCellId returns the ParentCellId field value if set, zero value otherwise.
func (o *CaseCommentAttributes) GetParentCellId() string {
	if o == nil || o.ParentCellId == nil {
		var ret string
		return ret
	}
	return *o.ParentCellId
}

// GetParentCellIdOk returns a tuple with the ParentCellId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseCommentAttributes) GetParentCellIdOk() (*string, bool) {
	if o == nil || o.ParentCellId == nil {
		return nil, false
	}
	return o.ParentCellId, true
}

// HasParentCellId returns a boolean if a field has been set.
func (o *CaseCommentAttributes) HasParentCellId() bool {
	return o != nil && o.ParentCellId != nil
}

// SetParentCellId gets a reference to the given string and assigns it to the ParentCellId field.
func (o *CaseCommentAttributes) SetParentCellId(v string) {
	o.ParentCellId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CaseCommentAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ActionMetadata != nil {
		toSerialize["action_metadata"] = o.ActionMetadata
	}
	if o.AttachmentIds != nil {
		toSerialize["attachment_ids"] = o.AttachmentIds
	}
	toSerialize["comment"] = o.Comment
	if o.MentionedUsersUuids != nil {
		toSerialize["mentioned_users_uuids"] = o.MentionedUsersUuids
	}
	if o.ParentCellId != nil {
		toSerialize["parent_cell_id"] = o.ParentCellId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CaseCommentAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionMetadata      map[string]interface{} `json:"action_metadata,omitempty"`
		AttachmentIds       []string               `json:"attachment_ids,omitempty"`
		Comment             *string                `json:"comment"`
		MentionedUsersUuids []string               `json:"mentioned_users_uuids,omitempty"`
		ParentCellId        *string                `json:"parent_cell_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Comment == nil {
		return fmt.Errorf("required field comment missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action_metadata", "attachment_ids", "comment", "mentioned_users_uuids", "parent_cell_id"})
	} else {
		return err
	}
	o.ActionMetadata = all.ActionMetadata
	o.AttachmentIds = all.AttachmentIds
	o.Comment = *all.Comment
	o.MentionedUsersUuids = all.MentionedUsersUuids
	o.ParentCellId = all.ParentCellId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
