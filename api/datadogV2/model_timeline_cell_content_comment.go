// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TimelineCellContentComment The content of a comment timeline cell.
type TimelineCellContentComment struct {
	// Attachments linked to the comment.
	Attachments []TimelineCellContentCommentAttachment `json:"attachments,omitempty"`
	// The text content of the comment. Supports Markdown formatting.
	Message string `json:"message"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentComment instantiates a new TimelineCellContentComment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentComment(message string) *TimelineCellContentComment {
	this := TimelineCellContentComment{}
	this.Message = message
	return &this
}

// NewTimelineCellContentCommentWithDefaults instantiates a new TimelineCellContentComment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentCommentWithDefaults() *TimelineCellContentComment {
	this := TimelineCellContentComment{}
	return &this
}

// GetAttachments returns the Attachments field value if set, zero value otherwise.
func (o *TimelineCellContentComment) GetAttachments() []TimelineCellContentCommentAttachment {
	if o == nil || o.Attachments == nil {
		var ret []TimelineCellContentCommentAttachment
		return ret
	}
	return o.Attachments
}

// GetAttachmentsOk returns a tuple with the Attachments field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentComment) GetAttachmentsOk() (*[]TimelineCellContentCommentAttachment, bool) {
	if o == nil || o.Attachments == nil {
		return nil, false
	}
	return &o.Attachments, true
}

// HasAttachments returns a boolean if a field has been set.
func (o *TimelineCellContentComment) HasAttachments() bool {
	return o != nil && o.Attachments != nil
}

// SetAttachments gets a reference to the given []TimelineCellContentCommentAttachment and assigns it to the Attachments field.
func (o *TimelineCellContentComment) SetAttachments(v []TimelineCellContentCommentAttachment) {
	o.Attachments = v
}

// GetMessage returns the Message field value.
func (o *TimelineCellContentComment) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Message
}

// GetMessageOk returns a tuple with the Message field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentComment) GetMessageOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Message, true
}

// SetMessage sets field value.
func (o *TimelineCellContentComment) SetMessage(v string) {
	o.Message = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentComment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Attachments != nil {
		toSerialize["attachments"] = o.Attachments
	}
	toSerialize["message"] = o.Message

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentComment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attachments []TimelineCellContentCommentAttachment `json:"attachments,omitempty"`
		Message     *string                                `json:"message"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Message == nil {
		return fmt.Errorf("required field message missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attachments", "message"})
	} else {
		return err
	}
	o.Attachments = all.Attachments
	o.Message = *all.Message

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
