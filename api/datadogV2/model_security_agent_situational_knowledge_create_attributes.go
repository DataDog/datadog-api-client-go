// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCreateAttributes Attributes for creating a situational knowledge entry.
type SecurityAgentSituationalKnowledgeCreateAttributes struct {
	// Optional data source scope for the entry (maximum 100 bytes).
	ApplicableDatasource datadog.NullableString `json:"applicable_datasource,omitempty"`
	// Situational knowledge statement (maximum 1,000 bytes).
	Content string `json:"content"`
	// Optional `RFC3339` UTC expiration timestamp in the future, or `null` if the entry never expires.
	ExpiresAt datadog.NullableTime `json:"expires_at,omitempty"`
	// Initial status of a new situational knowledge entry, `enabled` (active during investigations) or `disabled` (paused).
	Status *SecurityAgentSituationalKnowledgeCreateStatus `json:"status,omitempty"`
	// Optional list of up to 20 tags (each up to 60 bytes).
	Tags []string `json:"tags,omitempty"`
	// Optional short title for the entry (maximum 200 bytes).
	Title *string `json:"title,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeCreateAttributes instantiates a new SecurityAgentSituationalKnowledgeCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeCreateAttributes(content string) *SecurityAgentSituationalKnowledgeCreateAttributes {
	this := SecurityAgentSituationalKnowledgeCreateAttributes{}
	this.Content = content
	var status SecurityAgentSituationalKnowledgeCreateStatus = SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_ENABLED
	this.Status = &status
	return &this
}

// NewSecurityAgentSituationalKnowledgeCreateAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeCreateAttributesWithDefaults() *SecurityAgentSituationalKnowledgeCreateAttributes {
	this := SecurityAgentSituationalKnowledgeCreateAttributes{}
	var status SecurityAgentSituationalKnowledgeCreateStatus = SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_ENABLED
	this.Status = &status
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource.Get() == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource.Get()
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ApplicableDatasource.Get(), o.ApplicableDatasource.IsSet()
}

// HasApplicableDatasource returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasApplicableDatasource() bool {
	return o != nil && o.ApplicableDatasource.IsSet()
}

// SetApplicableDatasource gets a reference to the given datadog.NullableString and assigns it to the ApplicableDatasource field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource.Set(&v)
}

// SetApplicableDatasourceNil sets the value for ApplicableDatasource to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetApplicableDatasourceNil() {
	o.ApplicableDatasource.Set(nil)
}

// UnsetApplicableDatasource ensures that no value is present for ApplicableDatasource, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) UnsetApplicableDatasource() {
	o.ApplicableDatasource.Unset()
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetContent(v string) {
	o.Content = v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetExpiresAt() time.Time {
	if o == nil || o.ExpiresAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt.Get()
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpiresAt.Get(), o.ExpiresAt.IsSet()
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasExpiresAt() bool {
	return o != nil && o.ExpiresAt.IsSet()
}

// SetExpiresAt gets a reference to the given datadog.NullableTime and assigns it to the ExpiresAt field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetExpiresAt(v time.Time) {
	o.ExpiresAt.Set(&v)
}

// SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetExpiresAtNil() {
	o.ExpiresAt.Set(nil)
}

// UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) UnsetExpiresAt() {
	o.ExpiresAt.Unset()
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetStatus() SecurityAgentSituationalKnowledgeCreateStatus {
	if o == nil || o.Status == nil {
		var ret SecurityAgentSituationalKnowledgeCreateStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeCreateStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given SecurityAgentSituationalKnowledgeCreateStatus and assigns it to the Status field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetStatus(v SecurityAgentSituationalKnowledgeCreateStatus) {
	o.Status = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetTitle(v string) {
	o.Title = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ApplicableDatasource.IsSet() {
		toSerialize["applicable_datasource"] = o.ApplicableDatasource.Get()
	}
	toSerialize["content"] = o.Content
	if o.ExpiresAt.IsSet() {
		toSerialize["expires_at"] = o.ExpiresAt.Get()
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource datadog.NullableString                         `json:"applicable_datasource,omitempty"`
		Content              *string                                        `json:"content"`
		ExpiresAt            datadog.NullableTime                           `json:"expires_at,omitempty"`
		Status               *SecurityAgentSituationalKnowledgeCreateStatus `json:"status,omitempty"`
		Tags                 []string                                       `json:"tags,omitempty"`
		Title                *string                                        `json:"title,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "content", "expires_at", "status", "tags", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	o.Content = *all.Content
	o.ExpiresAt = all.ExpiresAt
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	o.Tags = all.Tags
	o.Title = all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
