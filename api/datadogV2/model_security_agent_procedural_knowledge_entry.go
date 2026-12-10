// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentProceduralKnowledgeEntry A procedure.
type SecurityAgentProceduralKnowledgeEntry struct {
	// The UUID of the user who saved this version.
	AuthorUuid string `json:"author_uuid"`
	// The steps Bits Security Analyst follows.
	Content string `json:"content"`
	// When this version was saved. Same as `modified_at`.
	CreatedAt time.Time `json:"created_at"`
	// The ID of the procedure.
	KnowledgeId string `json:"knowledge_id"`
	// When this version was saved.
	ModifiedAt time.Time `json:"modified_at"`
	// The name of the procedure, unique in the organization.
	Name string `json:"name"`
	// The status of a saved procedure. Bits Security Analyst follows `enabled` procedures only.
	Status SecurityAgentProceduralKnowledgeEntryStatus `json:"status"`
	// The signal tags the procedure applies to, as `key:value` or `key:*`. Empty when the procedure applies to
	// every investigation.
	Tags []string `json:"tags"`
	// The version of the procedure, incremented by each change.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentProceduralKnowledgeEntry instantiates a new SecurityAgentProceduralKnowledgeEntry object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentProceduralKnowledgeEntry(authorUuid string, content string, createdAt time.Time, knowledgeId string, modifiedAt time.Time, name string, status SecurityAgentProceduralKnowledgeEntryStatus, tags []string, version int64) *SecurityAgentProceduralKnowledgeEntry {
	this := SecurityAgentProceduralKnowledgeEntry{}
	this.AuthorUuid = authorUuid
	this.Content = content
	this.CreatedAt = createdAt
	this.KnowledgeId = knowledgeId
	this.ModifiedAt = modifiedAt
	this.Name = name
	this.Status = status
	this.Tags = tags
	this.Version = version
	return &this
}

// NewSecurityAgentProceduralKnowledgeEntryWithDefaults instantiates a new SecurityAgentProceduralKnowledgeEntry object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentProceduralKnowledgeEntryWithDefaults() *SecurityAgentProceduralKnowledgeEntry {
	this := SecurityAgentProceduralKnowledgeEntry{}
	return &this
}

// GetAuthorUuid returns the AuthorUuid field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetAuthorUuid() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.AuthorUuid
}

// GetAuthorUuidOk returns a tuple with the AuthorUuid field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetAuthorUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorUuid, true
}

// SetAuthorUuid sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetAuthorUuid(v string) {
	o.AuthorUuid = v
}

// GetContent returns the Content field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetKnowledgeId returns the KnowledgeId field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetKnowledgeId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.KnowledgeId
}

// GetKnowledgeIdOk returns a tuple with the KnowledgeId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetKnowledgeIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.KnowledgeId, true
}

// SetKnowledgeId sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetKnowledgeId(v string) {
	o.KnowledgeId = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetName returns the Name field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetName(v string) {
	o.Name = v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetStatus() SecurityAgentProceduralKnowledgeEntryStatus {
	if o == nil {
		var ret SecurityAgentProceduralKnowledgeEntryStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetStatusOk() (*SecurityAgentProceduralKnowledgeEntryStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetStatus(v SecurityAgentProceduralKnowledgeEntryStatus) {
	o.Status = v
}

// GetTags returns the Tags field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetTags(v []string) {
	o.Tags = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentProceduralKnowledgeEntry) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeEntry) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentProceduralKnowledgeEntry) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentProceduralKnowledgeEntry) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["author_uuid"] = o.AuthorUuid
	toSerialize["content"] = o.Content
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["knowledge_id"] = o.KnowledgeId
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["name"] = o.Name
	toSerialize["status"] = o.Status
	toSerialize["tags"] = o.Tags
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentProceduralKnowledgeEntry) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthorUuid  *string                                      `json:"author_uuid"`
		Content     *string                                      `json:"content"`
		CreatedAt   *time.Time                                   `json:"created_at"`
		KnowledgeId *string                                      `json:"knowledge_id"`
		ModifiedAt  *time.Time                                   `json:"modified_at"`
		Name        *string                                      `json:"name"`
		Status      *SecurityAgentProceduralKnowledgeEntryStatus `json:"status"`
		Tags        *[]string                                    `json:"tags"`
		Version     *int64                                       `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	if all.KnowledgeId == nil {
		return fmt.Errorf("required field knowledge_id missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author_uuid", "content", "created_at", "knowledge_id", "modified_at", "name", "status", "tags", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AuthorUuid = *all.AuthorUuid
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.KnowledgeId = *all.KnowledgeId
	o.ModifiedAt = *all.ModifiedAt
	o.Name = *all.Name
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = *all.Tags
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
