// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeAttributes Attributes of the global knowledge, shown as General Org Context in Datadog.
type SecurityAgentGlobalKnowledgeAttributes struct {
	// The UUID of the user who saved this version. `null` when the organization never saved one.
	AuthorUuid datadog.NullableString `json:"author_uuid"`
	// The document Bits Security Analyst reads. Empty when the organization never saved one.
	Content string `json:"content"`
	// When this version was saved. `null` when the organization never saved one.
	ModifiedAt datadog.NullableTime `json:"modified_at"`
	// The version of the document, incremented by each change. Saving the current content again does not change
	// it. `0` when the organization never saved one.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGlobalKnowledgeAttributes instantiates a new SecurityAgentGlobalKnowledgeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGlobalKnowledgeAttributes(authorUuid datadog.NullableString, content string, modifiedAt datadog.NullableTime, version int64) *SecurityAgentGlobalKnowledgeAttributes {
	this := SecurityAgentGlobalKnowledgeAttributes{}
	this.AuthorUuid = authorUuid
	this.Content = content
	this.ModifiedAt = modifiedAt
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
	toSerialize["modified_at"] = o.ModifiedAt.Get()
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGlobalKnowledgeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthorUuid datadog.NullableString `json:"author_uuid"`
		Content    *string                `json:"content"`
		ModifiedAt datadog.NullableTime   `json:"modified_at"`
		Version    *int64                 `json:"version"`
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
	if !all.ModifiedAt.IsSet() {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author_uuid", "content", "modified_at", "version"})
	} else {
		return err
	}
	o.AuthorUuid = all.AuthorUuid
	o.Content = *all.Content
	o.ModifiedAt = all.ModifiedAt
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
