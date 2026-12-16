// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCreateAttributes Attributes of a situational knowledge entry to create (a context entry, shown as Situational Context in
// Datadog).
type SecurityAgentSituationalKnowledgeCreateAttributes struct {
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

// NewSecurityAgentSituationalKnowledgeCreateAttributes instantiates a new SecurityAgentSituationalKnowledgeCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeCreateAttributes(content string, status SecurityAgentSituationalKnowledgeStatus) *SecurityAgentSituationalKnowledgeCreateAttributes {
	this := SecurityAgentSituationalKnowledgeCreateAttributes{}
	this.Content = content
	this.Status = status
	return &this
}

// NewSecurityAgentSituationalKnowledgeCreateAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeCreateAttributesWithDefaults() *SecurityAgentSituationalKnowledgeCreateAttributes {
	this := SecurityAgentSituationalKnowledgeCreateAttributes{}
	return &this
}

// GetApplicableDatasource returns the ApplicableDatasource field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetApplicableDatasource() string {
	if o == nil || o.ApplicableDatasource == nil {
		var ret string
		return ret
	}
	return *o.ApplicableDatasource
}

// GetApplicableDatasourceOk returns a tuple with the ApplicableDatasource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetApplicableDatasourceOk() (*string, bool) {
	if o == nil || o.ApplicableDatasource == nil {
		return nil, false
	}
	return o.ApplicableDatasource, true
}

// HasApplicableDatasource returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasApplicableDatasource() bool {
	return o != nil && o.ApplicableDatasource != nil
}

// SetApplicableDatasource gets a reference to the given string and assigns it to the ApplicableDatasource field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetApplicableDatasource(v string) {
	o.ApplicableDatasource = &v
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

// GetExpirationTime returns the ExpirationTime field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetExpirationTime() time.Time {
	if o == nil || o.ExpirationTime == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpirationTime
}

// GetExpirationTimeOk returns a tuple with the ExpirationTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetExpirationTimeOk() (*time.Time, bool) {
	if o == nil || o.ExpirationTime == nil {
		return nil, false
	}
	return o.ExpirationTime, true
}

// HasExpirationTime returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) HasExpirationTime() bool {
	return o != nil && o.ExpirationTime != nil
}

// SetExpirationTime gets a reference to the given time.Time and assigns it to the ExpirationTime field.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetExpirationTime(v time.Time) {
	o.ExpirationTime = &v
}

// GetStatus returns the Status field value.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = v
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
func (o *SecurityAgentSituationalKnowledgeCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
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
