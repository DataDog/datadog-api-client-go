// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeAttributes Attributes of the organization's global knowledge.
type SecurityAgentGlobalKnowledgeAttributes struct {
	// UUID of the user who saved this version. `null` when the organization never saved it.
	AuthorUuid datadog.NullableString `json:"author_uuid"`
	// The document, in Markdown. Empty when the organization never saved it or cleared it.
	Content string `json:"content"`
	// When this version was saved. Same as `modified_at`. `null` when the organization never saved it.
	CreatedAt datadog.NullableTime `json:"created_at"`
	// ID of the document. `null` when the organization never saved it.
	KnowledgeId datadog.NullableString `json:"knowledge_id"`
	// The maximum length of `content`, in bytes.
	MaxContentsLength int64 `json:"max_contents_length"`
	// When this version was saved. `null` when the organization never saved it.
	ModifiedAt datadog.NullableTime `json:"modified_at"`
	// The organization ID.
	OrgId int64 `json:"org_id"`
	// Version of the document, incremented by each change. `0` when the organization never saved it.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGlobalKnowledgeAttributes instantiates a new SecurityAgentGlobalKnowledgeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGlobalKnowledgeAttributes(authorUuid datadog.NullableString, content string, createdAt datadog.NullableTime, knowledgeId datadog.NullableString, maxContentsLength int64, modifiedAt datadog.NullableTime, orgId int64, version int64) *SecurityAgentGlobalKnowledgeAttributes {
	this := SecurityAgentGlobalKnowledgeAttributes{}
	this.AuthorUuid = authorUuid
	this.Content = content
	this.CreatedAt = createdAt
	this.KnowledgeId = knowledgeId
	this.MaxContentsLength = maxContentsLength
	this.ModifiedAt = modifiedAt
	this.OrgId = orgId
	this.Version = version
	return &this
}

// NewSecurityAgentGlobalKnowledgeAttributesWithDefaults instantiates a new SecurityAgentGlobalKnowledgeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGlobalKnowledgeAttributesWithDefaults() *SecurityAgentGlobalKnowledgeAttributes {
	this := SecurityAgentGlobalKnowledgeAttributes{}
	return &this
}

// GetAuthorUuid returns the AuthorUuid field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetAuthorUuid() string {
	if o == nil || o.AuthorUuid.Get() == nil {
		var ret string
		return ret
	}
	return *o.AuthorUuid.Get()
}

// GetAuthorUuidOk returns a tuple with the AuthorUuid field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetAuthorUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.AuthorUuid.Get(), o.AuthorUuid.IsSet()
}

// SetAuthorUuid sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetAuthorUuid(v string) {
	o.AuthorUuid.Set(&v)
}

// GetContent returns the Content field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt.Get()
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.CreatedAt.Get(), o.CreatedAt.IsSet()
}

// SetCreatedAt sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt.Set(&v)
}

// GetKnowledgeId returns the KnowledgeId field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetKnowledgeId() string {
	if o == nil || o.KnowledgeId.Get() == nil {
		var ret string
		return ret
	}
	return *o.KnowledgeId.Get()
}

// GetKnowledgeIdOk returns a tuple with the KnowledgeId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetKnowledgeIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.KnowledgeId.Get(), o.KnowledgeId.IsSet()
}

// SetKnowledgeId sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetKnowledgeId(v string) {
	o.KnowledgeId.Set(&v)
}

// GetMaxContentsLength returns the MaxContentsLength field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetMaxContentsLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxContentsLength
}

// GetMaxContentsLengthOk returns a tuple with the MaxContentsLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetMaxContentsLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxContentsLength, true
}

// SetMaxContentsLength sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetMaxContentsLength(v int64) {
	o.MaxContentsLength = v
}

// GetModifiedAt returns the ModifiedAt field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetModifiedAt() time.Time {
	if o == nil || o.ModifiedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ModifiedAt.Get()
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModifiedAt.Get(), o.ModifiedAt.IsSet()
}

// SetModifiedAt sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt.Set(&v)
}

// GetOrgId returns the OrgId field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetOrgId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetOrgIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgId, true
}

// SetOrgId sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetOrgId(v int64) {
	o.OrgId = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentGlobalKnowledgeAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGlobalKnowledgeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["author_uuid"] = o.AuthorUuid.Get()
	toSerialize["content"] = o.Content
	toSerialize["created_at"] = o.CreatedAt.Get()
	toSerialize["knowledge_id"] = o.KnowledgeId.Get()
	toSerialize["max_contents_length"] = o.MaxContentsLength
	toSerialize["modified_at"] = o.ModifiedAt.Get()
	toSerialize["org_id"] = o.OrgId
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGlobalKnowledgeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthorUuid        datadog.NullableString `json:"author_uuid"`
		Content           *string                `json:"content"`
		CreatedAt         datadog.NullableTime   `json:"created_at"`
		KnowledgeId       datadog.NullableString `json:"knowledge_id"`
		MaxContentsLength *int64                 `json:"max_contents_length"`
		ModifiedAt        datadog.NullableTime   `json:"modified_at"`
		OrgId             *int64                 `json:"org_id"`
		Version           *int64                 `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.AuthorUuid.IsSet() {
		return fmt.Errorf("required field author_uuid missing")
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	if !all.CreatedAt.IsSet() {
		return fmt.Errorf("required field created_at missing")
	}
	if !all.KnowledgeId.IsSet() {
		return fmt.Errorf("required field knowledge_id missing")
	}
	if all.MaxContentsLength == nil {
		return fmt.Errorf("required field max_contents_length missing")
	}
	if !all.ModifiedAt.IsSet() {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.OrgId == nil {
		return fmt.Errorf("required field org_id missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author_uuid", "content", "created_at", "knowledge_id", "max_contents_length", "modified_at", "org_id", "version"})
	} else {
		return err
	}
	o.AuthorUuid = all.AuthorUuid
	o.Content = *all.Content
	o.CreatedAt = all.CreatedAt
	o.KnowledgeId = all.KnowledgeId
	o.MaxContentsLength = *all.MaxContentsLength
	o.ModifiedAt = all.ModifiedAt
	o.OrgId = *all.OrgId
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
