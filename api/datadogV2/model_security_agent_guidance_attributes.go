// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceAttributes Attributes of a Bits Security Analyst guidance entry.
type SecurityAgentGuidanceAttributes struct {
	// Guidance instructions or playbook content (maximum 30,000 Unicode characters).
	Content string `json:"content"`
	// Timestamp when the guidance entry was created.
	CreatedAt time.Time `json:"created_at"`
	// Unique name of the guidance entry (maximum 200 bytes).
	Name string `json:"name"`
	// Status of a guidance entry (`enabled` or `disabled`).
	Status SecurityAgentGuidanceStatus `json:"status"`
	// Signal-tag scopes (`key:value` or `key:*`, up to 20 tags, 60 bytes each). Empty for unscoped guidance.
	Tags []string `json:"tags,omitempty"`
	// Timestamp when the guidance entry was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// UUID of the author of the latest version.
	UpdatedBy string `json:"updated_by"`
	// Current monotonically increasing version number.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGuidanceAttributes instantiates a new SecurityAgentGuidanceAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGuidanceAttributes(content string, createdAt time.Time, name string, status SecurityAgentGuidanceStatus, updatedAt time.Time, updatedBy string, version int64) *SecurityAgentGuidanceAttributes {
	this := SecurityAgentGuidanceAttributes{}
	this.Content = content
	this.CreatedAt = createdAt
	this.Name = name
	this.Status = status
	this.UpdatedAt = updatedAt
	this.UpdatedBy = updatedBy
	this.Version = version
	return &this
}

// NewSecurityAgentGuidanceAttributesWithDefaults instantiates a new SecurityAgentGuidanceAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGuidanceAttributesWithDefaults() *SecurityAgentGuidanceAttributes {
	this := SecurityAgentGuidanceAttributes{}
	var status SecurityAgentGuidanceStatus = SECURITYAGENTGUIDANCESTATUS_ENABLED
	this.Status = status
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentGuidanceAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentGuidanceAttributes) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentGuidanceAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentGuidanceAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetName returns the Name field value.
func (o *SecurityAgentGuidanceAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityAgentGuidanceAttributes) SetName(v string) {
	o.Name = v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentGuidanceAttributes) GetStatus() SecurityAgentGuidanceStatus {
	if o == nil {
		var ret SecurityAgentGuidanceStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetStatusOk() (*SecurityAgentGuidanceStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentGuidanceAttributes) SetStatus(v SecurityAgentGuidanceStatus) {
	o.Status = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentGuidanceAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *SecurityAgentGuidanceAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *SecurityAgentGuidanceAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetUpdatedBy returns the UpdatedBy field value.
func (o *SecurityAgentGuidanceAttributes) GetUpdatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetUpdatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedBy, true
}

// SetUpdatedBy sets field value.
func (o *SecurityAgentGuidanceAttributes) SetUpdatedBy(v string) {
	o.UpdatedBy = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentGuidanceAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentGuidanceAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGuidanceAttributes) MarshalJSON() ([]byte, error) {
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
	toSerialize["name"] = o.Name
	toSerialize["status"] = o.Status
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["updated_by"] = o.UpdatedBy
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGuidanceAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content   *string                      `json:"content"`
		CreatedAt *time.Time                   `json:"created_at"`
		Name      *string                      `json:"name"`
		Status    *SecurityAgentGuidanceStatus `json:"status"`
		Tags      []string                     `json:"tags,omitempty"`
		UpdatedAt *time.Time                   `json:"updated_at"`
		UpdatedBy *string                      `json:"updated_by"`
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
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	if all.UpdatedBy == nil {
		return fmt.Errorf("required field updated_by missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "created_at", "name", "status", "tags", "updated_at", "updated_by", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.Name = *all.Name
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = all.Tags
	o.UpdatedAt = *all.UpdatedAt
	o.UpdatedBy = *all.UpdatedBy
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
