// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeRequestAttributes The fields of a situational knowledge entry to save.
type SecurityAgentSituationalKnowledgeRequestAttributes struct {
	// The data source the entry applies to, at most 100 bytes. Omit it for every data source.
	ApplicableDatasource *string `json:"applicable_datasource,omitempty"`
	// Approve a `pending_approval` entry. Requires `status` `enabled` and `expected_version`.
	Approve *bool `json:"approve,omitempty"`
	// The note Bits Security Analyst reads, at most 1000 bytes. Must not be empty.
	Content string `json:"content"`
	// The version of the entry the caller reviewed. When set, the request fails with `409` if the entry changed
	// since. Required to edit or approve a `pending_approval` entry.
	ExpectedVersion *int64 `json:"expected_version,omitempty"`
	// When the entry expires, in UTC. A new entry's expiration must be in the future. Omit it for an entry that
	// never expires.
	ExpirationTime *time.Time `json:"expiration_time,omitempty"`
	// An identifier of where the entry came from, at most 100 bytes.
	KnowledgeSourceId *string `json:"knowledge_source_id,omitempty"`
	// A status other than `deleted`. To save: a new entry must be `enabled` or `disabled`, and `pending_approval`
	// is only accepted when updating an entry that is already pending.
	Status SecurityAgentSituationalKnowledgeNonDeletedStatus `json:"status"`
	// The tags of the entry, at most 20 of at most 60 bytes each.
	Tags []string `json:"tags,omitempty"`
	// The title of the entry, at most 200 bytes. A blank title is saved as none.
	Title *string `json:"title,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeRequestAttributes instantiates a new SecurityAgentSituationalKnowledgeRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeRequestAttributes(content string, status SecurityAgentSituationalKnowledgeNonDeletedStatus) *SecurityAgentSituationalKnowledgeRequestAttributes {
	this := SecurityAgentSituationalKnowledgeRequestAttributes{}
	this.Content = content
	this.Status = status
	return &this
}

// NewSecurityAgentSituationalKnowledgeRequestAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeRequestAttributesWithDefaults() *SecurityAgentSituationalKnowledgeRequestAttributes {
	this := SecurityAgentSituationalKnowledgeRequestAttributes{}
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil || o.ApplicableDatasource == nil {
		return nil, false
	}
	return o.ApplicableDatasource, true
}

// HasApplicableDatasource returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasApplicableDatasource() bool {
	return o != nil && o.ApplicableDatasource != nil
}

// SetApplicableDatasource gets a reference to the given string and assigns it to the ApplicableDatasource field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource = &v
}

// GetApprove returns the Approve field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetApprove() bool {
	if o == nil || o.Approve == nil {
		var ret bool
		return ret
	}
	return *o.Approve
}

// GetApproveOk returns a tuple with the Approve field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetApproveOk() (*bool, bool) {
	if o == nil || o.Approve == nil {
		return nil, false
	}
	return o.Approve, true
}

// HasApprove returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasApprove() bool {
	return o != nil && o.Approve != nil
}

// SetApprove gets a reference to the given bool and assigns it to the Approve field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetApprove(v bool) {
	o.Approve = &v
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetContent(v string) {
	o.Content = v
}

// GetExpectedVersion returns the ExpectedVersion field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetExpectedVersion() int64 {
	if o == nil || o.ExpectedVersion == nil {
		var ret int64
		return ret
	}
	return *o.ExpectedVersion
}

// GetExpectedVersionOk returns a tuple with the ExpectedVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetExpectedVersionOk() (*int64, bool) {
	if o == nil || o.ExpectedVersion == nil {
		return nil, false
	}
	return o.ExpectedVersion, true
}

// HasExpectedVersion returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasExpectedVersion() bool {
	return o != nil && o.ExpectedVersion != nil
}

// SetExpectedVersion gets a reference to the given int64 and assigns it to the ExpectedVersion field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetExpectedVersion(v int64) {
	o.ExpectedVersion = &v
}

// GetExpirationTime returns the ExpirationTime field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetExpirationTime() time.Time {
	if o == nil || o.ExpirationTime == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpirationTime
}

// GetExpirationTimeOk returns a tuple with the ExpirationTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetExpirationTimeOk() (*time.Time, bool) {
	if o == nil || o.ExpirationTime == nil {
		return nil, false
	}
	return o.ExpirationTime, true
}

// HasExpirationTime returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasExpirationTime() bool {
	return o != nil && o.ExpirationTime != nil
}

// SetExpirationTime gets a reference to the given time.Time and assigns it to the ExpirationTime field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetExpirationTime(v time.Time) {
	o.ExpirationTime = &v
}

// GetKnowledgeSourceId returns the KnowledgeSourceId field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetKnowledgeSourceId() string {
	if o == nil || o.KnowledgeSourceId == nil {
		var ret string
		return ret
	}
	return *o.KnowledgeSourceId
}

// GetKnowledgeSourceIdOk returns a tuple with the KnowledgeSourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetKnowledgeSourceIdOk() (*string, bool) {
	if o == nil || o.KnowledgeSourceId == nil {
		return nil, false
	}
	return o.KnowledgeSourceId, true
}

// HasKnowledgeSourceId returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasKnowledgeSourceId() bool {
	return o != nil && o.KnowledgeSourceId != nil
}

// SetKnowledgeSourceId gets a reference to the given string and assigns it to the KnowledgeSourceId field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetKnowledgeSourceId(v string) {
	o.KnowledgeSourceId = &v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetStatus() SecurityAgentSituationalKnowledgeNonDeletedStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeNonDeletedStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeNonDeletedStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetStatus(v SecurityAgentSituationalKnowledgeNonDeletedStatus) {
	o.Status = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) SetTitle(v string) {
	o.Title = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ApplicableDatasource != nil {
		toSerialize["applicable_datasource"] = o.ApplicableDatasource
	}
	if o.Approve != nil {
		toSerialize["approve"] = o.Approve
	}
	toSerialize["content"] = o.Content
	if o.ExpectedVersion != nil {
		toSerialize["expected_version"] = o.ExpectedVersion
	}
	if o.ExpirationTime != nil {
		if o.ExpirationTime.Nanosecond() == 0 {
			toSerialize["expiration_time"] = o.ExpirationTime.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["expiration_time"] = o.ExpirationTime.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.KnowledgeSourceId != nil {
		toSerialize["knowledge_source_id"] = o.KnowledgeSourceId
	}
	toSerialize["status"] = o.Status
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
func (o *SecurityAgentSituationalKnowledgeRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource *string                                            `json:"applicable_datasource,omitempty"`
		Approve              *bool                                              `json:"approve,omitempty"`
		Content              *string                                            `json:"content"`
		ExpectedVersion      *int64                                             `json:"expected_version,omitempty"`
		ExpirationTime       *time.Time                                         `json:"expiration_time,omitempty"`
		KnowledgeSourceId    *string                                            `json:"knowledge_source_id,omitempty"`
		Status               *SecurityAgentSituationalKnowledgeNonDeletedStatus `json:"status"`
		Tags                 []string                                           `json:"tags,omitempty"`
		Title                *string                                            `json:"title,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "approve", "content", "expected_version", "expiration_time", "knowledge_source_id", "status", "tags", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	o.Approve = all.Approve
	o.Content = *all.Content
	o.ExpectedVersion = all.ExpectedVersion
	o.ExpirationTime = all.ExpirationTime
	o.KnowledgeSourceId = all.KnowledgeSourceId
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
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
