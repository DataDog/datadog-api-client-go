// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CaseUpdateCommentAttributes Attributes for updating a comment.
type CaseUpdateCommentAttributes struct {
	// UUIDs of attachments to link to the comment. The attachments must already be uploaded to the work item. Attachments already linked to the comment are preserved.
	AttachmentIds []string `json:"attachment_ids,omitempty"`
	// The updated comment message. Supports Markdown formatting. The maximum length is 20,000 characters.
	Comment string `json:"comment"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCaseUpdateCommentAttributes instantiates a new CaseUpdateCommentAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCaseUpdateCommentAttributes(comment string) *CaseUpdateCommentAttributes {
	this := CaseUpdateCommentAttributes{}
	this.Comment = comment
	return &this
}

// NewCaseUpdateCommentAttributesWithDefaults instantiates a new CaseUpdateCommentAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCaseUpdateCommentAttributesWithDefaults() *CaseUpdateCommentAttributes {
	this := CaseUpdateCommentAttributes{}
	return &this
}

// GetAttachmentIds returns the AttachmentIds field value if set, zero value otherwise.
func (o *CaseUpdateCommentAttributes) GetAttachmentIds() []string {
	if o == nil || o.AttachmentIds == nil {
		var ret []string
		return ret
	}
	return o.AttachmentIds
}

// GetAttachmentIdsOk returns a tuple with the AttachmentIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseUpdateCommentAttributes) GetAttachmentIdsOk() (*[]string, bool) {
	if o == nil || o.AttachmentIds == nil {
		return nil, false
	}
	return &o.AttachmentIds, true
}

// HasAttachmentIds returns a boolean if a field has been set.
func (o *CaseUpdateCommentAttributes) HasAttachmentIds() bool {
	return o != nil && o.AttachmentIds != nil
}

// SetAttachmentIds gets a reference to the given []string and assigns it to the AttachmentIds field.
func (o *CaseUpdateCommentAttributes) SetAttachmentIds(v []string) {
	o.AttachmentIds = v
}

// GetComment returns the Comment field value.
func (o *CaseUpdateCommentAttributes) GetComment() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Comment
}

// GetCommentOk returns a tuple with the Comment field value
// and a boolean to check if the value has been set.
func (o *CaseUpdateCommentAttributes) GetCommentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Comment, true
}

// SetComment sets field value.
func (o *CaseUpdateCommentAttributes) SetComment(v string) {
	o.Comment = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CaseUpdateCommentAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AttachmentIds != nil {
		toSerialize["attachment_ids"] = o.AttachmentIds
	}
	toSerialize["comment"] = o.Comment

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CaseUpdateCommentAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AttachmentIds []string `json:"attachment_ids,omitempty"`
		Comment       *string  `json:"comment"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Comment == nil {
		return fmt.Errorf("required field comment missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attachment_ids", "comment"})
	} else {
		return err
	}
	o.AttachmentIds = all.AttachmentIds
	o.Comment = *all.Comment

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
