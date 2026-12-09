// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeVersionAttributes Attributes of a single situational knowledge version.
type SecurityAgentSituationalKnowledgeVersionAttributes struct {
	// Statement content at this version.
	Content string `json:"content"`
	// Timestamp when this version was created.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the author who created this version.
	CreatedBy string `json:"created_by"`
	// Lifecycle status of a situational knowledge entry: `enabled` (active during investigations),
	// `disabled` (paused), or `pending_approval` (AI-suggested memory awaiting analyst review).
	Status SecurityAgentSituationalKnowledgeStatus `json:"status"`
	// Tags at this version.
	Tags []string `json:"tags,omitempty"`
	// Short title at this version.
	Title datadog.NullableString `json:"title,omitempty"`
	// Version number.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeVersionAttributes instantiates a new SecurityAgentSituationalKnowledgeVersionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeVersionAttributes(content string, createdAt time.Time, createdBy string, status SecurityAgentSituationalKnowledgeStatus, version int64) *SecurityAgentSituationalKnowledgeVersionAttributes {
	this := SecurityAgentSituationalKnowledgeVersionAttributes{}
	this.Content = content
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.Status = status
	this.Version = version
	return &this
}

// NewSecurityAgentSituationalKnowledgeVersionAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeVersionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeVersionAttributesWithDefaults() *SecurityAgentSituationalKnowledgeVersionAttributes {
	this := SecurityAgentSituationalKnowledgeVersionAttributes{}
	var status SecurityAgentSituationalKnowledgeStatus = SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED
	this.Status = status
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetTitle() string {
	if o == nil || o.Title.Get() == nil {
		var ret string
		return ret
	}
	return *o.Title.Get()
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Title.Get(), o.Title.IsSet()
}

// HasTitle returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) HasTitle() bool {
	return o != nil && o.Title.IsSet()
}

// SetTitle gets a reference to the given datadog.NullableString and assigns it to the Title field.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetTitle(v string) {
	o.Title.Set(&v)
}

// SetTitleNil sets the value for Title to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetTitleNil() {
	o.Title.Set(nil)
}

// UnsetTitle ensures that no value is present for Title, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) UnsetTitle() {
	o.Title.Unset()
}

// GetVersion returns the Version field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeVersionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["content"] = o.Content
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["status"] = o.Status
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Title.IsSet() {
		toSerialize["title"] = o.Title.Get()
	}
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeVersionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content   *string                                  `json:"content"`
		CreatedAt *time.Time                               `json:"created_at"`
		CreatedBy *string                                  `json:"created_by"`
		Status    *SecurityAgentSituationalKnowledgeStatus `json:"status"`
		Tags      []string                                 `json:"tags,omitempty"`
		Title     datadog.NullableString                   `json:"title,omitempty"`
		Version   *int64                                   `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "created_at", "created_by", "status", "tags", "title", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = all.Tags
	o.Title = all.Title
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
