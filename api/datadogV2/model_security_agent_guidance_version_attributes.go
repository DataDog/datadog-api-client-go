// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceVersionAttributes Attributes of a single guidance version.
type SecurityAgentGuidanceVersionAttributes struct {
	// Guidance content at this version.
	Content string `json:"content"`
	// Timestamp when this version was created.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the author who created this version.
	CreatedBy string `json:"created_by"`
	// Guidance name at this version.
	Name string `json:"name"`
	// Status of a guidance entry (`enabled` or `disabled`).
	Status SecurityAgentGuidanceStatus `json:"status"`
	// Signal-tag scopes at this version.
	Tags []string `json:"tags,omitempty"`
	// Version number.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGuidanceVersionAttributes instantiates a new SecurityAgentGuidanceVersionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGuidanceVersionAttributes(content string, createdAt time.Time, createdBy string, name string, status SecurityAgentGuidanceStatus, version int64) *SecurityAgentGuidanceVersionAttributes {
	this := SecurityAgentGuidanceVersionAttributes{}
	this.Content = content
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.Name = name
	this.Status = status
	this.Version = version
	return &this
}

// NewSecurityAgentGuidanceVersionAttributesWithDefaults instantiates a new SecurityAgentGuidanceVersionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGuidanceVersionAttributesWithDefaults() *SecurityAgentGuidanceVersionAttributes {
	this := SecurityAgentGuidanceVersionAttributes{}
	var status SecurityAgentGuidanceStatus = SECURITYAGENTGUIDANCESTATUS_ENABLED
	this.Status = status
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentGuidanceVersionAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentGuidanceVersionAttributes) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentGuidanceVersionAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentGuidanceVersionAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *SecurityAgentGuidanceVersionAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *SecurityAgentGuidanceVersionAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetName returns the Name field value.
func (o *SecurityAgentGuidanceVersionAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityAgentGuidanceVersionAttributes) SetName(v string) {
	o.Name = v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentGuidanceVersionAttributes) GetStatus() SecurityAgentGuidanceStatus {
	if o == nil {
		var ret SecurityAgentGuidanceStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetStatusOk() (*SecurityAgentGuidanceStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentGuidanceVersionAttributes) SetStatus(v SecurityAgentGuidanceStatus) {
	o.Status = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceVersionAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceVersionAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentGuidanceVersionAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentGuidanceVersionAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceVersionAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentGuidanceVersionAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGuidanceVersionAttributes) MarshalJSON() ([]byte, error) {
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
	toSerialize["name"] = o.Name
	toSerialize["status"] = o.Status
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGuidanceVersionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content   *string                      `json:"content"`
		CreatedAt *time.Time                   `json:"created_at"`
		CreatedBy *string                      `json:"created_by"`
		Name      *string                      `json:"name"`
		Status    *SecurityAgentGuidanceStatus `json:"status"`
		Tags      []string                     `json:"tags,omitempty"`
		Version   *int64                       `json:"version"`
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
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "created_at", "created_by", "name", "status", "tags", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.Name = *all.Name
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = all.Tags
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
