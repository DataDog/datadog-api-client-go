// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeEntry A situational knowledge entry.
type SecurityAgentSituationalKnowledgeEntry struct {
	// The data source the entry applies to. `null` when it applies to every data source.
	ApplicableDatasource datadog.NullableString `json:"applicable_datasource"`
	// The UUID of the user who saved this version.
	AuthorUuid string `json:"author_uuid"`
	// The note Bits Security Analyst reads.
	Content string `json:"content"`
	// When this version was saved. Same as `modified_at`.
	CreatedAt time.Time `json:"created_at"`
	// When the entry expires. `null` when it never expires.
	ExpirationTime datadog.NullableTime `json:"expiration_time"`
	// The ID of the entry.
	KnowledgeId string `json:"knowledge_id"`
	// An identifier of where the entry came from. `null` when not set.
	KnowledgeSourceId datadog.NullableString `json:"knowledge_source_id"`
	// When this version was saved.
	ModifiedAt time.Time `json:"modified_at"`
	// Read-only. Where an entry Bits Security Analyst learned came from. `null` for entries saved by users and when
	// the source cannot be resolved.
	Source NullableSecurityAgentSituationalKnowledgeSource `json:"source"`
	// The status of an entry. Bits Security Analyst reads `enabled` entries only. `pending_approval` marks an entry
	// Bits Security Analyst suggested, which waits for review. `deleted` is only returned by the delete endpoint.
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

// NewSecurityAgentSituationalKnowledgeEntry instantiates a new SecurityAgentSituationalKnowledgeEntry object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeEntry(applicableDatasource datadog.NullableString, authorUuid string, content string, createdAt time.Time, expirationTime datadog.NullableTime, knowledgeId string, knowledgeSourceId datadog.NullableString, modifiedAt time.Time, source NullableSecurityAgentSituationalKnowledgeSource, status SecurityAgentSituationalKnowledgeStatus, tags []string, title datadog.NullableString, version int64) *SecurityAgentSituationalKnowledgeEntry {
	this := SecurityAgentSituationalKnowledgeEntry{}
	this.ApplicableDatasource = applicableDatasource
	this.AuthorUuid = authorUuid
	this.Content = content
	this.CreatedAt = createdAt
	this.ExpirationTime = expirationTime
	this.KnowledgeId = knowledgeId
	this.KnowledgeSourceId = knowledgeSourceId
	this.ModifiedAt = modifiedAt
	this.Source = source
	this.Status = status
	this.Tags = tags
	this.Title = title
	this.Version = version
	return &this
}

// NewSecurityAgentSituationalKnowledgeEntryWithDefaults instantiates a new SecurityAgentSituationalKnowledgeEntry object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeEntryWithDefaults() *SecurityAgentSituationalKnowledgeEntry {
	this := SecurityAgentSituationalKnowledgeEntry{}
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource.Get() == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource.Get()
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ApplicableDatasource.Get(), o.ApplicableDatasource.IsSet()
}

// SetApplicableDatasource sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetApplicableDatasource(v string) {
	o.ApplicableDatasource.Set(&v)
}

// GetAuthorUuid returns the AuthorUuid field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetAuthorUuid() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.AuthorUuid
}

// GetAuthorUuidOk returns a tuple with the AuthorUuid field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetAuthorUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorUuid, true
}

// SetAuthorUuid sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetAuthorUuid(v string) {
	o.AuthorUuid = v
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetExpirationTime returns the ExpirationTime field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetExpirationTime() time.Time {
	if o == nil || o.ExpirationTime.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpirationTime.Get()
}

// GetExpirationTimeOk returns a tuple with the ExpirationTime field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetExpirationTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpirationTime.Get(), o.ExpirationTime.IsSet()
}

// SetExpirationTime sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetExpirationTime(v time.Time) {
	o.ExpirationTime.Set(&v)
}

// GetKnowledgeId returns the KnowledgeId field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetKnowledgeId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.KnowledgeId
}

// GetKnowledgeIdOk returns a tuple with the KnowledgeId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetKnowledgeIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.KnowledgeId, true
}

// SetKnowledgeId sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetKnowledgeId(v string) {
	o.KnowledgeId = v
}

// GetKnowledgeSourceId returns the KnowledgeSourceId field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetKnowledgeSourceId() string {
	if o == nil || o.KnowledgeSourceId.Get() == nil {
		var ret string
		return ret
	}
	return *o.KnowledgeSourceId.Get()
}

// GetKnowledgeSourceIdOk returns a tuple with the KnowledgeSourceId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetKnowledgeSourceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.KnowledgeSourceId.Get(), o.KnowledgeSourceId.IsSet()
}

// SetKnowledgeSourceId sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetKnowledgeSourceId(v string) {
	o.KnowledgeSourceId.Set(&v)
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetSource returns the Source field value.
// If the value is explicit nil, the zero value for SecurityAgentSituationalKnowledgeSource will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetSource() SecurityAgentSituationalKnowledgeSource {
	if o == nil || o.Source.Get() == nil {
		var ret SecurityAgentSituationalKnowledgeSource
		return ret
	}
	return *o.Source.Get()
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetSourceOk() (*SecurityAgentSituationalKnowledgeSource, bool) {
	if o == nil {
		return nil, false
	}
	return o.Source.Get(), o.Source.IsSet()
}

// SetSource sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetSource(v SecurityAgentSituationalKnowledgeSource) {
	o.Source.Set(&v)
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = v
}

// GetTags returns the Tags field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetTitle() string {
	if o == nil || o.Title.Get() == nil {
		var ret string
		return ret
	}
	return *o.Title.Get()
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeEntry) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Title.Get(), o.Title.IsSet()
}

// SetTitle sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetTitle(v string) {
	o.Title.Set(&v)
}

// GetVersion returns the Version field value.
func (o *SecurityAgentSituationalKnowledgeEntry) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeEntry) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentSituationalKnowledgeEntry) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeEntry) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["applicable_datasource"] = o.ApplicableDatasource.Get()
	toSerialize["author_uuid"] = o.AuthorUuid
	toSerialize["content"] = o.Content
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["expiration_time"] = o.ExpirationTime.Get()
	toSerialize["knowledge_id"] = o.KnowledgeId
	toSerialize["knowledge_source_id"] = o.KnowledgeSourceId.Get()
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["source"] = o.Source.Get()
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
func (o *SecurityAgentSituationalKnowledgeEntry) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource datadog.NullableString                          `json:"applicable_datasource"`
		AuthorUuid           *string                                         `json:"author_uuid"`
		Content              *string                                         `json:"content"`
		CreatedAt            *time.Time                                      `json:"created_at"`
		ExpirationTime       datadog.NullableTime                            `json:"expiration_time"`
		KnowledgeId          *string                                         `json:"knowledge_id"`
		KnowledgeSourceId    datadog.NullableString                          `json:"knowledge_source_id"`
		ModifiedAt           *time.Time                                      `json:"modified_at"`
		Source               NullableSecurityAgentSituationalKnowledgeSource `json:"source"`
		Status               *SecurityAgentSituationalKnowledgeStatus        `json:"status"`
		Tags                 *[]string                                       `json:"tags"`
		Title                datadog.NullableString                          `json:"title"`
		Version              *int64                                          `json:"version"`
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
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if !all.ExpirationTime.IsSet() {
		return fmt.Errorf("required field expiration_time missing")
	}
	if all.KnowledgeId == nil {
		return fmt.Errorf("required field knowledge_id missing")
	}
	if !all.KnowledgeSourceId.IsSet() {
		return fmt.Errorf("required field knowledge_source_id missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if !all.Source.IsSet() {
		return fmt.Errorf("required field source missing")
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
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "author_uuid", "content", "created_at", "expiration_time", "knowledge_id", "knowledge_source_id", "modified_at", "source", "status", "tags", "title", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	o.AuthorUuid = *all.AuthorUuid
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.ExpirationTime = all.ExpirationTime
	o.KnowledgeId = *all.KnowledgeId
	o.KnowledgeSourceId = all.KnowledgeSourceId
	o.ModifiedAt = *all.ModifiedAt
	o.Source = all.Source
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
