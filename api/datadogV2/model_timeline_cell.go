// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TimelineCell Attributes of a timeline cell, representing a single event in a work item's chronological activity log (for example, a comment, status change, or assignment update).
type TimelineCell struct {
	// Optional client-specific metadata attached when the timeline cell was created.
	ActionMetadata map[string]interface{} `json:"action_metadata,omitempty"`
	// The author of the timeline cell. Currently only user authors are supported.
	Author *TimelineCellAuthor `json:"author,omitempty"`
	// Whether replies can be posted to this timeline cell using `parent_cell_id`.
	CanReply *bool `json:"can_reply,omitempty"`
	// The content payload of a timeline cell, varying by cell type. Cell types without a typed payload do not match any of these schemas, so strictly typed clients receive their `cell_content` unparsed.
	CellContent *TimelineCellContent `json:"cell_content,omitempty"`
	// Timestamp of when the cell was created
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Timestamp of when the cell was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	// The UUID of the user who deleted the cell.
	DeletedBy *string `json:"deleted_by,omitempty"`
	// Timestamp of when the cell was last modified
	ModifiedAt *time.Time `json:"modified_at,omitempty"`
	// The UUID of the root timeline cell this cell replies to. Omitted for root cells.
	ParentCellId *string `json:"parent_cell_id,omitempty"`
	// The number of active direct replies to this root timeline cell. Always 0 for reply cells.
	ReplyCount *int64 `json:"reply_count,omitempty"`
	// The type of the timeline event. `COMMENT` cells carry a comment message, `CASE_CREATED` the work item's initial fields, `CASE_LIFECYCLE` a status change, `ATTRIBUTE_UPDATE` and `CUSTOM_ATTRIBUTE_UPDATED` a field change. The other types have no typed content, so strictly typed clients receive their `cell_content` unparsed.
	Type *TimelineCellType `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCell instantiates a new TimelineCell object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCell() *TimelineCell {
	this := TimelineCell{}
	return &this
}

// NewTimelineCellWithDefaults instantiates a new TimelineCell object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellWithDefaults() *TimelineCell {
	this := TimelineCell{}
	return &this
}

// GetActionMetadata returns the ActionMetadata field value if set, zero value otherwise.
func (o *TimelineCell) GetActionMetadata() map[string]interface{} {
	if o == nil || o.ActionMetadata == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.ActionMetadata
}

// GetActionMetadataOk returns a tuple with the ActionMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetActionMetadataOk() (*map[string]interface{}, bool) {
	if o == nil || o.ActionMetadata == nil {
		return nil, false
	}
	return &o.ActionMetadata, true
}

// HasActionMetadata returns a boolean if a field has been set.
func (o *TimelineCell) HasActionMetadata() bool {
	return o != nil && o.ActionMetadata != nil
}

// SetActionMetadata gets a reference to the given map[string]interface{} and assigns it to the ActionMetadata field.
func (o *TimelineCell) SetActionMetadata(v map[string]interface{}) {
	o.ActionMetadata = v
}

// GetAuthor returns the Author field value if set, zero value otherwise.
func (o *TimelineCell) GetAuthor() TimelineCellAuthor {
	if o == nil || o.Author == nil {
		var ret TimelineCellAuthor
		return ret
	}
	return *o.Author
}

// GetAuthorOk returns a tuple with the Author field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetAuthorOk() (*TimelineCellAuthor, bool) {
	if o == nil || o.Author == nil {
		return nil, false
	}
	return o.Author, true
}

// HasAuthor returns a boolean if a field has been set.
func (o *TimelineCell) HasAuthor() bool {
	return o != nil && o.Author != nil
}

// SetAuthor gets a reference to the given TimelineCellAuthor and assigns it to the Author field.
func (o *TimelineCell) SetAuthor(v TimelineCellAuthor) {
	o.Author = &v
}

// GetCanReply returns the CanReply field value if set, zero value otherwise.
func (o *TimelineCell) GetCanReply() bool {
	if o == nil || o.CanReply == nil {
		var ret bool
		return ret
	}
	return *o.CanReply
}

// GetCanReplyOk returns a tuple with the CanReply field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetCanReplyOk() (*bool, bool) {
	if o == nil || o.CanReply == nil {
		return nil, false
	}
	return o.CanReply, true
}

// HasCanReply returns a boolean if a field has been set.
func (o *TimelineCell) HasCanReply() bool {
	return o != nil && o.CanReply != nil
}

// SetCanReply gets a reference to the given bool and assigns it to the CanReply field.
func (o *TimelineCell) SetCanReply(v bool) {
	o.CanReply = &v
}

// GetCellContent returns the CellContent field value if set, zero value otherwise.
func (o *TimelineCell) GetCellContent() TimelineCellContent {
	if o == nil || o.CellContent == nil {
		var ret TimelineCellContent
		return ret
	}
	return *o.CellContent
}

// GetCellContentOk returns a tuple with the CellContent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetCellContentOk() (*TimelineCellContent, bool) {
	if o == nil || o.CellContent == nil {
		return nil, false
	}
	return o.CellContent, true
}

// HasCellContent returns a boolean if a field has been set.
func (o *TimelineCell) HasCellContent() bool {
	return o != nil && o.CellContent != nil
}

// SetCellContent gets a reference to the given TimelineCellContent and assigns it to the CellContent field.
func (o *TimelineCell) SetCellContent(v TimelineCellContent) {
	o.CellContent = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *TimelineCell) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *TimelineCell) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *TimelineCell) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetDeletedAt returns the DeletedAt field value if set, zero value otherwise.
func (o *TimelineCell) GetDeletedAt() time.Time {
	if o == nil || o.DeletedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.DeletedAt
}

// GetDeletedAtOk returns a tuple with the DeletedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetDeletedAtOk() (*time.Time, bool) {
	if o == nil || o.DeletedAt == nil {
		return nil, false
	}
	return o.DeletedAt, true
}

// HasDeletedAt returns a boolean if a field has been set.
func (o *TimelineCell) HasDeletedAt() bool {
	return o != nil && o.DeletedAt != nil
}

// SetDeletedAt gets a reference to the given time.Time and assigns it to the DeletedAt field.
func (o *TimelineCell) SetDeletedAt(v time.Time) {
	o.DeletedAt = &v
}

// GetDeletedBy returns the DeletedBy field value if set, zero value otherwise.
func (o *TimelineCell) GetDeletedBy() string {
	if o == nil || o.DeletedBy == nil {
		var ret string
		return ret
	}
	return *o.DeletedBy
}

// GetDeletedByOk returns a tuple with the DeletedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetDeletedByOk() (*string, bool) {
	if o == nil || o.DeletedBy == nil {
		return nil, false
	}
	return o.DeletedBy, true
}

// HasDeletedBy returns a boolean if a field has been set.
func (o *TimelineCell) HasDeletedBy() bool {
	return o != nil && o.DeletedBy != nil
}

// SetDeletedBy gets a reference to the given string and assigns it to the DeletedBy field.
func (o *TimelineCell) SetDeletedBy(v string) {
	o.DeletedBy = &v
}

// GetModifiedAt returns the ModifiedAt field value if set, zero value otherwise.
func (o *TimelineCell) GetModifiedAt() time.Time {
	if o == nil || o.ModifiedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil || o.ModifiedAt == nil {
		return nil, false
	}
	return o.ModifiedAt, true
}

// HasModifiedAt returns a boolean if a field has been set.
func (o *TimelineCell) HasModifiedAt() bool {
	return o != nil && o.ModifiedAt != nil
}

// SetModifiedAt gets a reference to the given time.Time and assigns it to the ModifiedAt field.
func (o *TimelineCell) SetModifiedAt(v time.Time) {
	o.ModifiedAt = &v
}

// GetParentCellId returns the ParentCellId field value if set, zero value otherwise.
func (o *TimelineCell) GetParentCellId() string {
	if o == nil || o.ParentCellId == nil {
		var ret string
		return ret
	}
	return *o.ParentCellId
}

// GetParentCellIdOk returns a tuple with the ParentCellId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetParentCellIdOk() (*string, bool) {
	if o == nil || o.ParentCellId == nil {
		return nil, false
	}
	return o.ParentCellId, true
}

// HasParentCellId returns a boolean if a field has been set.
func (o *TimelineCell) HasParentCellId() bool {
	return o != nil && o.ParentCellId != nil
}

// SetParentCellId gets a reference to the given string and assigns it to the ParentCellId field.
func (o *TimelineCell) SetParentCellId(v string) {
	o.ParentCellId = &v
}

// GetReplyCount returns the ReplyCount field value if set, zero value otherwise.
func (o *TimelineCell) GetReplyCount() int64 {
	if o == nil || o.ReplyCount == nil {
		var ret int64
		return ret
	}
	return *o.ReplyCount
}

// GetReplyCountOk returns a tuple with the ReplyCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetReplyCountOk() (*int64, bool) {
	if o == nil || o.ReplyCount == nil {
		return nil, false
	}
	return o.ReplyCount, true
}

// HasReplyCount returns a boolean if a field has been set.
func (o *TimelineCell) HasReplyCount() bool {
	return o != nil && o.ReplyCount != nil
}

// SetReplyCount gets a reference to the given int64 and assigns it to the ReplyCount field.
func (o *TimelineCell) SetReplyCount(v int64) {
	o.ReplyCount = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *TimelineCell) GetType() TimelineCellType {
	if o == nil || o.Type == nil {
		var ret TimelineCellType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCell) GetTypeOk() (*TimelineCellType, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *TimelineCell) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given TimelineCellType and assigns it to the Type field.
func (o *TimelineCell) SetType(v TimelineCellType) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCell) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ActionMetadata != nil {
		toSerialize["action_metadata"] = o.ActionMetadata
	}
	if o.Author != nil {
		toSerialize["author"] = o.Author
	}
	if o.CanReply != nil {
		toSerialize["can_reply"] = o.CanReply
	}
	if o.CellContent != nil {
		toSerialize["cell_content"] = o.CellContent
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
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
	if o.ModifiedAt != nil {
		if o.ModifiedAt.Nanosecond() == 0 {
			toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.ParentCellId != nil {
		toSerialize["parent_cell_id"] = o.ParentCellId
	}
	if o.ReplyCount != nil {
		toSerialize["reply_count"] = o.ReplyCount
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
func (o *TimelineCell) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionMetadata map[string]interface{} `json:"action_metadata,omitempty"`
		Author         *TimelineCellAuthor    `json:"author,omitempty"`
		CanReply       *bool                  `json:"can_reply,omitempty"`
		CellContent    *TimelineCellContent   `json:"cell_content,omitempty"`
		CreatedAt      *time.Time             `json:"created_at,omitempty"`
		DeletedAt      *time.Time             `json:"deleted_at,omitempty"`
		DeletedBy      *string                `json:"deleted_by,omitempty"`
		ModifiedAt     *time.Time             `json:"modified_at,omitempty"`
		ParentCellId   *string                `json:"parent_cell_id,omitempty"`
		ReplyCount     *int64                 `json:"reply_count,omitempty"`
		Type           *TimelineCellType      `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action_metadata", "author", "can_reply", "cell_content", "created_at", "deleted_at", "deleted_by", "modified_at", "parent_cell_id", "reply_count", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ActionMetadata = all.ActionMetadata
	o.Author = all.Author
	o.CanReply = all.CanReply
	o.CellContent = all.CellContent
	o.CreatedAt = all.CreatedAt
	o.DeletedAt = all.DeletedAt
	o.DeletedBy = all.DeletedBy
	o.ModifiedAt = all.ModifiedAt
	o.ParentCellId = all.ParentCellId
	o.ReplyCount = all.ReplyCount
	if all.Type != nil && !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
