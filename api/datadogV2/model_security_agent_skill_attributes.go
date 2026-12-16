// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSkillAttributes Attributes of a skill, also called a playbook.
type SecurityAgentSkillAttributes struct {
	// The UUID of the user who saved this version.
	AuthorUuid string `json:"author_uuid"`
	// The steps Bits Security Analyst follows.
	Content string `json:"content"`
	// When this version was saved.
	ModifiedAt time.Time `json:"modified_at"`
	// The name of the skill, unique in the organization.
	Name string `json:"name"`
	// The status of a skill. Bits Security Analyst follows `enabled` skills only. These operations only
	// ever return `enabled` or `disabled`: entries awaiting review in Datadog never appear in them.
	Status SecurityAgentSkillStatus `json:"status"`
	// The signal tags the skill applies to, as `key:value` or `key:*`, in lowercase. Empty when the skill
	// applies to every investigation.
	Tags []string `json:"tags"`
	// The version of the skill, incremented by each change.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSkillAttributes instantiates a new SecurityAgentSkillAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSkillAttributes(authorUuid string, content string, modifiedAt time.Time, name string, status SecurityAgentSkillStatus, tags []string, version int64) *SecurityAgentSkillAttributes {
	this := SecurityAgentSkillAttributes{}
	this.AuthorUuid = authorUuid
	this.Content = content
	this.ModifiedAt = modifiedAt
	this.Name = name
	this.Status = status
	this.Tags = tags
	this.Version = version
	return &this
}

// NewSecurityAgentSkillAttributesWithDefaults instantiates a new SecurityAgentSkillAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSkillAttributesWithDefaults() *SecurityAgentSkillAttributes {
	this := SecurityAgentSkillAttributes{}
	return &this
}

// GetAuthorUuid returns the AuthorUuid field value.
func (o *SecurityAgentSkillAttributes) GetAuthorUuid() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.AuthorUuid
}

// GetAuthorUuidOk returns a tuple with the AuthorUuid field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetAuthorUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorUuid, true
}

// SetAuthorUuid sets field value.
func (o *SecurityAgentSkillAttributes) SetAuthorUuid(v string) {
	o.AuthorUuid = v
}

// GetContent returns the Content field value.
func (o *SecurityAgentSkillAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSkillAttributes) SetContent(v string) {
	o.Content = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *SecurityAgentSkillAttributes) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *SecurityAgentSkillAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetName returns the Name field value.
func (o *SecurityAgentSkillAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityAgentSkillAttributes) SetName(v string) {
	o.Name = v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSkillAttributes) GetStatus() SecurityAgentSkillStatus {
	if o == nil {
		var ret SecurityAgentSkillStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetStatusOk() (*SecurityAgentSkillStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSkillAttributes) SetStatus(v SecurityAgentSkillStatus) {
	o.Status = v
}

// GetTags returns the Tags field value.
func (o *SecurityAgentSkillAttributes) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *SecurityAgentSkillAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentSkillAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSkillAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentSkillAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSkillAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["author_uuid"] = o.AuthorUuid
	toSerialize["content"] = o.Content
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
func (o *SecurityAgentSkillAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthorUuid *string                   `json:"author_uuid"`
		Content    *string                   `json:"content"`
		ModifiedAt *time.Time                `json:"modified_at"`
		Name       *string                   `json:"name"`
		Status     *SecurityAgentSkillStatus `json:"status"`
		Tags       *[]string                 `json:"tags"`
		Version    *int64                    `json:"version"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"author_uuid", "content", "modified_at", "name", "status", "tags", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AuthorUuid = *all.AuthorUuid
	o.Content = *all.Content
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
