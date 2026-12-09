// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeUpdateAttributes Attributes for partially updating a situational knowledge entry.
type SecurityAgentSituationalKnowledgeUpdateAttributes struct {
	// Updated data source scope (maximum 100 bytes). Omit to leave it unchanged, or pass `null` to clear it.
	ApplicableDatasource datadog.NullableString `json:"applicable_datasource,omitempty"`
	// Updated situational knowledge statement (maximum 1,000 bytes).
	Content *string `json:"content,omitempty"`
	// Version number for optimistic locking. Returns `409 Conflict` if the entry changed.
	// Required when approving a `pending_approval` entry; an approval without it returns `400 Bad Request`.
	ExpectedVersion *int64 `json:"expected_version,omitempty"`
	// Updated `RFC3339` UTC expiration timestamp. Omit to leave it unchanged, or pass `null` to clear it so the entry never expires.
	ExpiresAt datadog.NullableTime `json:"expires_at,omitempty"`
	// Lifecycle status of a situational knowledge entry: `enabled` (active during investigations),
	// `disabled` (paused), or `pending_approval` (AI-suggested memory awaiting analyst review).
	Status *SecurityAgentSituationalKnowledgeStatus `json:"status,omitempty"`
	// Updated list of up to 20 tags (each up to 60 bytes).
	Tags []string `json:"tags,omitempty"`
	// Updated short title (maximum 200 bytes). Omit to leave it unchanged.
	Title *string `json:"title,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeUpdateAttributes instantiates a new SecurityAgentSituationalKnowledgeUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeUpdateAttributes() *SecurityAgentSituationalKnowledgeUpdateAttributes {
	this := SecurityAgentSituationalKnowledgeUpdateAttributes{}
	var status SecurityAgentSituationalKnowledgeStatus = SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED
	this.Status = &status
	return &this
}

// NewSecurityAgentSituationalKnowledgeUpdateAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeUpdateAttributesWithDefaults() *SecurityAgentSituationalKnowledgeUpdateAttributes {
	this := SecurityAgentSituationalKnowledgeUpdateAttributes{}
	var status SecurityAgentSituationalKnowledgeStatus = SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED
	this.Status = &status
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource.Get() == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource.Get()
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ApplicableDatasource.Get(), o.ApplicableDatasource.IsSet()
}

// HasApplicableDatasource returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasApplicableDatasource() bool {
	return o != nil && o.ApplicableDatasource.IsSet()
}

// SetApplicableDatasource gets a reference to the given datadog.NullableString and assigns it to the ApplicableDatasource field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource.Set(&v)
}

// SetApplicableDatasourceNil sets the value for ApplicableDatasource to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetApplicableDatasourceNil() {
	o.ApplicableDatasource.Set(nil)
}

// UnsetApplicableDatasource ensures that no value is present for ApplicableDatasource, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) UnsetApplicableDatasource() {
	o.ApplicableDatasource.Unset()
}

// GetContent returns the Content field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetContent() string {
	if o == nil || o.Content == nil {
		var ret string
		return ret
	}
	return *o.Content
}

// GetContentOk returns a tuple with the Content field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetContentOk() (*string, bool) {
	if o == nil || o.Content == nil {
		return nil, false
	}
	return o.Content, true
}

// HasContent returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasContent() bool {
	return o != nil && o.Content != nil
}

// SetContent gets a reference to the given string and assigns it to the Content field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetContent(v string) {
	o.Content = &v
}

// GetExpectedVersion returns the ExpectedVersion field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetExpectedVersion() int64 {
	if o == nil || o.ExpectedVersion == nil {
		var ret int64
		return ret
	}
	return *o.ExpectedVersion
}

// GetExpectedVersionOk returns a tuple with the ExpectedVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetExpectedVersionOk() (*int64, bool) {
	if o == nil || o.ExpectedVersion == nil {
		return nil, false
	}
	return o.ExpectedVersion, true
}

// HasExpectedVersion returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasExpectedVersion() bool {
	return o != nil && o.ExpectedVersion != nil
}

// SetExpectedVersion gets a reference to the given int64 and assigns it to the ExpectedVersion field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetExpectedVersion(v int64) {
	o.ExpectedVersion = &v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetExpiresAt() time.Time {
	if o == nil || o.ExpiresAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt.Get()
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpiresAt.Get(), o.ExpiresAt.IsSet()
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasExpiresAt() bool {
	return o != nil && o.ExpiresAt.IsSet()
}

// SetExpiresAt gets a reference to the given datadog.NullableTime and assigns it to the ExpiresAt field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetExpiresAt(v time.Time) {
	o.ExpiresAt.Set(&v)
}

// SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetExpiresAtNil() {
	o.ExpiresAt.Set(nil)
}

// UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) UnsetExpiresAt() {
	o.ExpiresAt.Unset()
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil || o.Status == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given SecurityAgentSituationalKnowledgeStatus and assigns it to the Status field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetTitle(v string) {
	o.Title = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ApplicableDatasource.IsSet() {
		toSerialize["applicable_datasource"] = o.ApplicableDatasource.Get()
	}
	if o.Content != nil {
		toSerialize["content"] = o.Content
	}
	if o.ExpectedVersion != nil {
		toSerialize["expected_version"] = o.ExpectedVersion
	}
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
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource datadog.NullableString                   `json:"applicable_datasource,omitempty"`
		Content              *string                                  `json:"content,omitempty"`
		ExpectedVersion      *int64                                   `json:"expected_version,omitempty"`
		ExpiresAt            datadog.NullableTime                     `json:"expires_at,omitempty"`
		Status               *SecurityAgentSituationalKnowledgeStatus `json:"status,omitempty"`
		Tags                 []string                                 `json:"tags,omitempty"`
		Title                *string                                  `json:"title,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "content", "expected_version", "expires_at", "status", "tags", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	o.Content = all.Content
	o.ExpectedVersion = all.ExpectedVersion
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
