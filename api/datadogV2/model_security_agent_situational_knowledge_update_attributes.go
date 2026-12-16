// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeUpdateAttributes Attributes that replace a situational knowledge entry (a context entry, shown as Situational Context in
// Datadog).
type SecurityAgentSituationalKnowledgeUpdateAttributes struct {
	// The data source the entry is about, for example `cloudtrail`, at most 100 characters. Investigations read
	// every enabled entry whatever this value is. An empty value, or one with leading or trailing whitespace,
	// returns `400`. Omit it when the entry is not about one data source.
	ApplicableDatasource *string `json:"applicable_datasource,omitempty"`
	// The note Bits Security Analyst reads, at most 1000 characters. Content that another entry already has,
	// including one awaiting review in Datadog, returns `409`.
	Content string `json:"content"`
	// When the entry expires, stored in UTC. It must be in the future when creating. Omit it to never expire.
	ExpirationTime *time.Time `json:"expiration_time,omitempty"`
	// The status of an entry. Bits Security Analyst reads `enabled` entries only. These operations only ever
	// return `enabled` or `disabled`: entries awaiting review in Datadog never appear in them. An entry past its
	// `expiration_time` keeps its status, and Bits Security Analyst no longer reads it.
	Status SecurityAgentSituationalKnowledgeStatus `json:"status"`
	// The tags of the entry, at most 20. Situational tags are free-form labels that keep their case: each is at
	// most 60 characters, not empty, and without leading or trailing whitespace. Unlike skill tags, they need
	// no `key:value` form.
	Tags []string `json:"tags,omitempty"`
	// The title of the entry, at most 200 characters. An empty title, or one with leading or trailing whitespace,
	// returns `400`.
	Title *string `json:"title,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeUpdateAttributes instantiates a new SecurityAgentSituationalKnowledgeUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeUpdateAttributes(content string, status SecurityAgentSituationalKnowledgeStatus) *SecurityAgentSituationalKnowledgeUpdateAttributes {
	this := SecurityAgentSituationalKnowledgeUpdateAttributes{}
	this.Content = content
	this.Status = status
	return &this
}

// NewSecurityAgentSituationalKnowledgeUpdateAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeUpdateAttributesWithDefaults() *SecurityAgentSituationalKnowledgeUpdateAttributes {
	this := SecurityAgentSituationalKnowledgeUpdateAttributes{}
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil || o.ApplicableDatasource == nil {
		return nil, false
	}
	return o.ApplicableDatasource, true
}

// HasApplicableDatasource returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasApplicableDatasource() bool {
	return o != nil && o.ApplicableDatasource != nil
}

// SetApplicableDatasource gets a reference to the given string and assigns it to the ApplicableDatasource field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource = &v
}

// GetContent returns the Content field value.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetContent(v string) {
	o.Content = v
}

// GetExpirationTime returns the ExpirationTime field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetExpirationTime() time.Time {
	if o == nil || o.ExpirationTime == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpirationTime
}

// GetExpirationTimeOk returns a tuple with the ExpirationTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetExpirationTimeOk() (*time.Time, bool) {
	if o == nil || o.ExpirationTime == nil {
		return nil, false
	}
	return o.ExpirationTime, true
}

// HasExpirationTime returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) HasExpirationTime() bool {
	return o != nil && o.ExpirationTime != nil
}

// SetExpirationTime gets a reference to the given time.Time and assigns it to the ExpirationTime field.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetExpirationTime(v time.Time) {
	o.ExpirationTime = &v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = v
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
	if o.ApplicableDatasource != nil {
		toSerialize["applicable_datasource"] = o.ApplicableDatasource
	}
	toSerialize["content"] = o.Content
	if o.ExpirationTime != nil {
		if o.ExpirationTime.Nanosecond() == 0 {
			toSerialize["expiration_time"] = o.ExpirationTime.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["expiration_time"] = o.ExpirationTime.Format("2006-01-02T15:04:05.000Z07:00")
		}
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
func (o *SecurityAgentSituationalKnowledgeUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplicableDatasource *string                                  `json:"applicable_datasource,omitempty"`
		Content              *string                                  `json:"content"`
		ExpirationTime       *time.Time                               `json:"expiration_time,omitempty"`
		Status               *SecurityAgentSituationalKnowledgeStatus `json:"status"`
		Tags                 []string                                 `json:"tags,omitempty"`
		Title                *string                                  `json:"title,omitempty"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"applicable_datasource", "content", "expiration_time", "status", "tags", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplicableDatasource = all.ApplicableDatasource
	o.Content = *all.Content
	o.ExpirationTime = all.ExpirationTime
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
