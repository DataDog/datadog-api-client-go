// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeVersionAttributes Attributes of a single global knowledge version.
type SecurityAgentGlobalKnowledgeVersionAttributes struct {
	// Document content captured in this version.
	Content string `json:"content"`
	// Timestamp when this version was created.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the author who created this version.
	CreatedBy string `json:"created_by"`
	// Version number.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGlobalKnowledgeVersionAttributes instantiates a new SecurityAgentGlobalKnowledgeVersionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGlobalKnowledgeVersionAttributes(content string, createdAt time.Time, createdBy string, version int64) *SecurityAgentGlobalKnowledgeVersionAttributes {
	this := SecurityAgentGlobalKnowledgeVersionAttributes{}
	this.Content = content
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.Version = version
	return &this
}

// NewSecurityAgentGlobalKnowledgeVersionAttributesWithDefaults instantiates a new SecurityAgentGlobalKnowledgeVersionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGlobalKnowledgeVersionAttributesWithDefaults() *SecurityAgentGlobalKnowledgeVersionAttributes {
	this := SecurityAgentGlobalKnowledgeVersionAttributes{}
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGlobalKnowledgeVersionAttributes) MarshalJSON() ([]byte, error) {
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
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGlobalKnowledgeVersionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content   *string    `json:"content"`
		CreatedAt *time.Time `json:"created_at"`
		CreatedBy *string    `json:"created_by"`
		Version   *int64     `json:"version"`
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
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "created_at", "created_by", "version"})
	} else {
		return err
	}
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
