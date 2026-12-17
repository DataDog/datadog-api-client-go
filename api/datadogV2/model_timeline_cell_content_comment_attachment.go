// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TimelineCellContentCommentAttachment An attachment linked to a comment timeline cell.
type TimelineCellContentCommentAttachment struct {
	// Timestamp of when the attachment was deleted.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	// The UUID of the user who deleted the attachment.
	DeletedBy *string `json:"deleted_by,omitempty"`
	// The UUID of the attachment.
	Id string `json:"id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentCommentAttachment instantiates a new TimelineCellContentCommentAttachment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentCommentAttachment(id string) *TimelineCellContentCommentAttachment {
	this := TimelineCellContentCommentAttachment{}
	this.Id = id
	return &this
}

// NewTimelineCellContentCommentAttachmentWithDefaults instantiates a new TimelineCellContentCommentAttachment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentCommentAttachmentWithDefaults() *TimelineCellContentCommentAttachment {
	this := TimelineCellContentCommentAttachment{}
	return &this
}

// GetDeletedAt returns the DeletedAt field value if set, zero value otherwise.
func (o *TimelineCellContentCommentAttachment) GetDeletedAt() time.Time {
	if o == nil || o.DeletedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.DeletedAt
}

// GetDeletedAtOk returns a tuple with the DeletedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCommentAttachment) GetDeletedAtOk() (*time.Time, bool) {
	if o == nil || o.DeletedAt == nil {
		return nil, false
	}
	return o.DeletedAt, true
}

// HasDeletedAt returns a boolean if a field has been set.
func (o *TimelineCellContentCommentAttachment) HasDeletedAt() bool {
	return o != nil && o.DeletedAt != nil
}

// SetDeletedAt gets a reference to the given time.Time and assigns it to the DeletedAt field.
func (o *TimelineCellContentCommentAttachment) SetDeletedAt(v time.Time) {
	o.DeletedAt = &v
}

// GetDeletedBy returns the DeletedBy field value if set, zero value otherwise.
func (o *TimelineCellContentCommentAttachment) GetDeletedBy() string {
	if o == nil || o.DeletedBy == nil {
		var ret string
		return ret
	}
	return *o.DeletedBy
}

// GetDeletedByOk returns a tuple with the DeletedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCommentAttachment) GetDeletedByOk() (*string, bool) {
	if o == nil || o.DeletedBy == nil {
		return nil, false
	}
	return o.DeletedBy, true
}

// HasDeletedBy returns a boolean if a field has been set.
func (o *TimelineCellContentCommentAttachment) HasDeletedBy() bool {
	return o != nil && o.DeletedBy != nil
}

// SetDeletedBy gets a reference to the given string and assigns it to the DeletedBy field.
func (o *TimelineCellContentCommentAttachment) SetDeletedBy(v string) {
	o.DeletedBy = &v
}

// GetId returns the Id field value.
func (o *TimelineCellContentCommentAttachment) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCommentAttachment) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *TimelineCellContentCommentAttachment) SetId(v string) {
	o.Id = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentCommentAttachment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DeletedAt != nil {
		if o.DeletedAt.Nanosecond() == 0 {
			toSerialize["deleted_at"] = o.DeletedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["deleted_at"] = o.DeletedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.DeletedBy != nil {
		toSerialize["deleted_by"] = o.DeletedBy
	}
	toSerialize["id"] = o.Id

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentCommentAttachment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DeletedAt *time.Time `json:"deleted_at,omitempty"`
		DeletedBy *string    `json:"deleted_by,omitempty"`
		Id        *string    `json:"id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"deleted_at", "deleted_by", "id"})
	} else {
		return err
	}
	o.DeletedAt = all.DeletedAt
	o.DeletedBy = all.DeletedBy
	o.Id = *all.Id

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
