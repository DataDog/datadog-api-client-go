// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeAttributes Attributes of a situational knowledge entry (a context entry, shown as Situational Context in Datadog).
type SecurityAgentSituationalKnowledgeAttributes struct {
	// The data source the entry is about. `null` when none is set.
	ApplicableDatasource datadog.NullableString `json:"applicable_datasource"`
	// Who saved this version: `bits` when Bits Security Analyst wrote the entry and no person has changed it since,
	// otherwise `user`.
	AuthorType *SecurityAgentSituationalKnowledgeAuthorType `json:"author_type,omitempty"`
	// The UUID of the user who saved this version. `00000000-0000-0000-0000-000000000000` when Bits Security
	// Analyst saved it (see `author_type`).
	AuthorUuid string `json:"author_uuid"`
	// The note Bits Security Analyst reads.
	Content string `json:"content"`
	// When the entry expires. `null` when it never expires.
	ExpirationTime datadog.NullableTime `json:"expiration_time"`
	// Whether Bits Security Analyst learned the entry. Stays `true` after a person edits it.
	LearnedByBits *bool `json:"learned_by_bits,omitempty"`
	// When this version was saved.
	ModifiedAt time.Time `json:"modified_at"`
	// The status of an entry. Bits Security Analyst reads `enabled` entries only. These operations only ever
	// return `enabled` or `disabled`: entries awaiting review in Datadog never appear in them. An entry past its
	// `expiration_time` keeps its status, and Bits Security Analyst no longer reads it.
	Status SecurityAgentSituationalKnowledgeStatus `json:"status"`
	// The tags of the entry. Empty when the entry has none.
	Tags []string `json:"tags"`
	// The title of the entry. `null` when the entry has none.
	Title datadog.NullableString `json:"title"`
	// The version of the entry, incremented by each change.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeAttributes instantiates a new SecurityAgentSituationalKnowledgeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeAttributes(applicableDatasource datadog.NullableString, authorUuid string, content string, expirationTime datadog.NullableTime, modifiedAt time.Time, status SecurityAgentSituationalKnowledgeStatus, tags []string, title datadog.NullableString, version int64) *SecurityAgentSituationalKnowledgeAttributes {
	this := SecurityAgentSituationalKnowledgeAttributes{}
	this.ApplicableDatasource = applicableDatasource
	this.AuthorUuid = authorUuid
	this.Content = content
	this.ExpirationTime = expirationTime
	this.ModifiedAt = modifiedAt
	this.Status = status
	this.Tags = tags
	this.Title = title
	this.Version = version
	return &this
}

// NewSecurityAgentSituationalKnowledgeAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeAttributesWithDefaults() *SecurityAgentSituationalKnowledgeAttributes {
	this := SecurityAgentSituationalKnowledgeAttributes{}
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource.Get() == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource.Get()
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ApplicableDatasource.Get(), o.ApplicableDatasource.IsSet()
}

// SetApplicableDatasource sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource.Set(&v)
}

// GetAuthorType returns the AuthorType field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetAuthorType() SecurityAgentSituationalKnowledgeAuthorType {
	if o == nil || o.AuthorType == nil {
		var ret SecurityAgentSituationalKnowledgeAuthorType
		return ret
	}
	return *o.AuthorType
}

// GetAuthorTypeOk returns a tuple with the AuthorType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetAuthorTypeOk() (*SecurityAgentSituationalKnowledgeAuthorType, bool) {
	if o == nil || o.AuthorType == nil {
		return nil, false
	}
	return o.AuthorType, true
}

// HasAuthorType returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasAuthorType() bool {
	return o != nil && o.AuthorType != nil
}

// SetAuthorType gets a reference to the given SecurityAgentSituationalKnowledgeAuthorType and assigns it to the AuthorType field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetAuthorType(v SecurityAgentSituationalKnowledgeAuthorType) {
	o.AuthorType = &v
}

// GetAuthorUuid returns the AuthorUuid field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetAuthorUuid() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.AuthorUuid
}

// GetAuthorUuidOk returns a tuple with the AuthorUuid field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetAuthorUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorUuid, true
}

// SetAuthorUuid sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetAuthorUuid(v string) {
	o.AuthorUuid = v
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetContent(v string) {
	o.Content = v
}

// GetExpirationTime returns the ExpirationTime field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetExpirationTime() time.Time {
	if o == nil || o.ExpirationTime.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpirationTime.Get()
}

// GetExpirationTimeOk returns a tuple with the ExpirationTime field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetExpirationTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpirationTime.Get(), o.ExpirationTime.IsSet()
}

// SetExpirationTime sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetExpirationTime(v time.Time) {
	o.ExpirationTime.Set(&v)
}

// GetLearnedByBits returns the LearnedByBits field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetLearnedByBits() bool {
	if o == nil || o.LearnedByBits == nil {
		var ret bool
		return ret
	}
	return *o.LearnedByBits
}

// GetLearnedByBitsOk returns a tuple with the LearnedByBits field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetLearnedByBitsOk() (*bool, bool) {
	if o == nil || o.LearnedByBits == nil {
		return nil, false
	}
	return o.LearnedByBits, true
}

// HasLearnedByBits returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasLearnedByBits() bool {
	return o != nil && o.LearnedByBits != nil
}

// SetLearnedByBits gets a reference to the given bool and assigns it to the LearnedByBits field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetLearnedByBits(v bool) {
	o.LearnedByBits = &v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = v
}

// GetTags returns the Tags field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTitle() string {
	if o == nil || o.Title.Get() == nil {
		var ret string
		return ret
	}
	return *o.Title.Get()
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Title.Get(), o.Title.IsSet()
}

// SetTitle sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetTitle(v string) {
	o.Title.Set(&v)
}

// GetVersion returns the Version field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["applicable_datasource"] = o.ApplicableDatasource.Get()
	if o.AuthorType != nil {
		toSerialize["author_type"] = o.AuthorType
	}
	toSerialize["author_uuid"] = o.AuthorUuid
	toSerialize["content"] = o.Content
	toSerialize["expiration_time"] = o.ExpirationTime.Get()
	if o.LearnedByBits != nil {
		toSerialize["learned_by_bits"] = o.LearnedByBits
	}
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["status"] = o.Status
	toSerialize["tags"] = o.Tags
	toSerialize["title"] = o.Title.Get()
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource datadog.NullableString                       `json:"applicable_datasource"`
		AuthorType           *SecurityAgentSituationalKnowledgeAuthorType `json:"author_type,omitempty"`
		AuthorUuid           *string                                      `json:"author_uuid"`
		Content              *string                                      `json:"content"`
		ExpirationTime       datadog.NullableTime                         `json:"expiration_time"`
		LearnedByBits        *bool                                        `json:"learned_by_bits,omitempty"`
		ModifiedAt           *time.Time                                   `json:"modified_at"`
		Status               *SecurityAgentSituationalKnowledgeStatus     `json:"status"`
		Tags                 *[]string                                    `json:"tags"`
		Title                datadog.NullableString                       `json:"title"`
		Version              *int64                                       `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.ApplicableDatasource.IsSet() {
		return fmt.Errorf("required field applicable_datasource missing")
	}
	if all.AuthorUuid == nil {
		return fmt.Errorf("required field author_uuid missing")
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	if !all.ExpirationTime.IsSet() {
		return fmt.Errorf("required field expiration_time missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	if !all.Title.IsSet() {
		return fmt.Errorf("required field title missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "author_type", "author_uuid", "content", "expiration_time", "learned_by_bits", "modified_at", "status", "tags", "title", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	if all.AuthorType != nil && !all.AuthorType.IsValid() {
		hasInvalidField = true
	} else {
		o.AuthorType = all.AuthorType
	}
	o.AuthorUuid = *all.AuthorUuid
	o.Content = *all.Content
	o.ExpirationTime = all.ExpirationTime
	o.LearnedByBits = all.LearnedByBits
	o.ModifiedAt = *all.ModifiedAt
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = *all.Tags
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
