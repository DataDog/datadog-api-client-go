// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeAttributes Attributes of a situational knowledge entry.
type SecurityAgentSituationalKnowledgeAttributes struct {
	// Optional data source scope for the entry (maximum 100 bytes).
	ApplicableDatasource datadog.NullableString `json:"applicable_datasource,omitempty"`
	// Situational knowledge statement (maximum 1,000 bytes).
	Content string `json:"content"`
	// Timestamp when the entry was created.
	CreatedAt time.Time `json:"created_at"`
	// Optional `RFC3339` UTC expiration timestamp, or `null` if the entry never expires.
	ExpiresAt datadog.NullableTime `json:"expires_at,omitempty"`
	// Read-only provenance information for a learned situational knowledge entry, or `null` for manually authored entries.
	Provenance NullableSecurityAgentKnowledgeProvenance `json:"provenance,omitempty"`
	// Lifecycle status of a situational knowledge entry: `enabled` (active during investigations),
	// `disabled` (paused), or `pending_approval` (AI-suggested memory awaiting analyst review).
	Status SecurityAgentSituationalKnowledgeStatus `json:"status"`
	// Optional list of up to 20 tags (each up to 60 bytes).
	Tags []string `json:"tags,omitempty"`
	// Optional short title for the entry (maximum 200 bytes).
	Title datadog.NullableString `json:"title,omitempty"`
	// Timestamp when the entry was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// UUID of the author of the latest version.
	UpdatedBy string `json:"updated_by"`
	// Current monotonically increasing version number.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeAttributes instantiates a new SecurityAgentSituationalKnowledgeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeAttributes(content string, createdAt time.Time, status SecurityAgentSituationalKnowledgeStatus, updatedAt time.Time, updatedBy string, version int64) *SecurityAgentSituationalKnowledgeAttributes {
	this := SecurityAgentSituationalKnowledgeAttributes{}
	this.Content = content
	this.CreatedAt = createdAt
	this.Status = status
	this.UpdatedAt = updatedAt
	this.UpdatedBy = updatedBy
	this.Version = version
	return &this
}

// NewSecurityAgentSituationalKnowledgeAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeAttributesWithDefaults() *SecurityAgentSituationalKnowledgeAttributes {
	this := SecurityAgentSituationalKnowledgeAttributes{}
	var status SecurityAgentSituationalKnowledgeStatus = SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED
	this.Status = status
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource.Get() == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource.Get()
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ApplicableDatasource.Get(), o.ApplicableDatasource.IsSet()
}

// HasApplicableDatasource returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasApplicableDatasource() bool {
	return o != nil && o.ApplicableDatasource.IsSet()
}

// SetApplicableDatasource gets a reference to the given datadog.NullableString and assigns it to the ApplicableDatasource field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource.Set(&v)
}

// SetApplicableDatasourceNil sets the value for ApplicableDatasource to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetApplicableDatasourceNil() {
	o.ApplicableDatasource.Set(nil)
}

// UnsetApplicableDatasource ensures that no value is present for ApplicableDatasource, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) UnsetApplicableDatasource() {
	o.ApplicableDatasource.Unset()
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetContent(v string) {
	o.Content = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeAttributes) GetExpiresAt() time.Time {
	if o == nil || o.ExpiresAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt.Get()
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpiresAt.Get(), o.ExpiresAt.IsSet()
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasExpiresAt() bool {
	return o != nil && o.ExpiresAt.IsSet()
}

// SetExpiresAt gets a reference to the given datadog.NullableTime and assigns it to the ExpiresAt field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetExpiresAt(v time.Time) {
	o.ExpiresAt.Set(&v)
}

// SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetExpiresAtNil() {
	o.ExpiresAt.Set(nil)
}

// UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) UnsetExpiresAt() {
	o.ExpiresAt.Unset()
}

// GetProvenance returns the Provenance field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeAttributes) GetProvenance() SecurityAgentKnowledgeProvenance {
	if o == nil || o.Provenance.Get() == nil {
		var ret SecurityAgentKnowledgeProvenance
		return ret
	}
	return *o.Provenance.Get()
}

// GetProvenanceOk returns a tuple with the Provenance field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetProvenanceOk() (*SecurityAgentKnowledgeProvenance, bool) {
	if o == nil {
		return nil, false
	}
	return o.Provenance.Get(), o.Provenance.IsSet()
}

// HasProvenance returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasProvenance() bool {
	return o != nil && o.Provenance.IsSet()
}

// SetProvenance gets a reference to the given NullableSecurityAgentKnowledgeProvenance and assigns it to the Provenance field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetProvenance(v SecurityAgentKnowledgeProvenance) {
	o.Provenance.Set(&v)
}

// SetProvenanceNil sets the value for Provenance to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetProvenanceNil() {
	o.Provenance.Set(nil)
}

// UnsetProvenance ensures that no value is present for Provenance, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) UnsetProvenance() {
	o.Provenance.Unset()
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTitle() string {
	if o == nil || o.Title.Get() == nil {
		var ret string
		return ret
	}
	return *o.Title.Get()
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Title.Get(), o.Title.IsSet()
}

// HasTitle returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) HasTitle() bool {
	return o != nil && o.Title.IsSet()
}

// SetTitle gets a reference to the given datadog.NullableString and assigns it to the Title field.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetTitle(v string) {
	o.Title.Set(&v)
}

// SetTitleNil sets the value for Title to be an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetTitleNil() {
	o.Title.Set(nil)
}

// UnsetTitle ensures that no value is present for Title, not even an explicit nil.
func (o *SecurityAgentSituationalKnowledgeAttributes) UnsetTitle() {
	o.Title.Unset()
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetUpdatedBy returns the UpdatedBy field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetUpdatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetUpdatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedBy, true
}

// SetUpdatedBy sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetUpdatedBy(v string) {
	o.UpdatedBy = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ApplicableDatasource.IsSet() {
		toSerialize["applicable_datasource"] = o.ApplicableDatasource.Get()
	}
	toSerialize["content"] = o.Content
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.ExpiresAt.IsSet() {
		toSerialize["expires_at"] = o.ExpiresAt.Get()
	}
	if o.Provenance.IsSet() {
		toSerialize["provenance"] = o.Provenance.Get()
	}
	toSerialize["status"] = o.Status
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Title.IsSet() {
		toSerialize["title"] = o.Title.Get()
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
func (o *SecurityAgentSituationalKnowledgeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource datadog.NullableString                   `json:"applicable_datasource,omitempty"`
		Content              *string                                  `json:"content"`
		CreatedAt            *time.Time                               `json:"created_at"`
		ExpiresAt            datadog.NullableTime                     `json:"expires_at,omitempty"`
		Provenance           NullableSecurityAgentKnowledgeProvenance `json:"provenance,omitempty"`
		Status               *SecurityAgentSituationalKnowledgeStatus `json:"status"`
		Tags                 []string                                 `json:"tags,omitempty"`
		Title                datadog.NullableString                   `json:"title,omitempty"`
		UpdatedAt            *time.Time                               `json:"updated_at"`
		UpdatedBy            *string                                  `json:"updated_by"`
		Version              *int64                                   `json:"version"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "content", "created_at", "expires_at", "provenance", "status", "tags", "title", "updated_at", "updated_by", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	o.Content = *all.Content
	o.CreatedAt = *all.CreatedAt
	o.ExpiresAt = all.ExpiresAt
	o.Provenance = all.Provenance
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = all.Tags
	o.Title = all.Title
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
