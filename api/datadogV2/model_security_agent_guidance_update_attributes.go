// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceUpdateAttributes Attributes for partially updating a guidance entry.
type SecurityAgentGuidanceUpdateAttributes struct {
	// Updated guidance instructions or playbook content (maximum 30,000 Unicode characters).
	Content *string `json:"content,omitempty"`
	// Optional version number for optimistic locking. Returns `409 Conflict` if the entry changed.
	ExpectedVersion *int64 `json:"expected_version,omitempty"`
	// Updated unique name of the guidance entry (maximum 200 bytes).
	Name *string `json:"name,omitempty"`
	// Status of a guidance entry (`enabled` or `disabled`).
	Status *SecurityAgentGuidanceStatus `json:"status,omitempty"`
	// Updated signal-tag scopes (`key:value` or `key:*`, up to 20 tags, 60 bytes each), stored in lowercase.
	Tags []string `json:"tags,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGuidanceUpdateAttributes instantiates a new SecurityAgentGuidanceUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGuidanceUpdateAttributes() *SecurityAgentGuidanceUpdateAttributes {
	this := SecurityAgentGuidanceUpdateAttributes{}
	var status SecurityAgentGuidanceStatus = SECURITYAGENTGUIDANCESTATUS_ENABLED
	this.Status = &status
	return &this
}

// NewSecurityAgentGuidanceUpdateAttributesWithDefaults instantiates a new SecurityAgentGuidanceUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGuidanceUpdateAttributesWithDefaults() *SecurityAgentGuidanceUpdateAttributes {
	this := SecurityAgentGuidanceUpdateAttributes{}
	var status SecurityAgentGuidanceStatus = SECURITYAGENTGUIDANCESTATUS_ENABLED
	this.Status = &status
	return &this
}

// GetContent returns the Content field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceUpdateAttributes) GetContent() string {
	if o == nil || o.Content == nil {
		var ret string
		return ret
	}
	return *o.Content
}

// GetContentOk returns a tuple with the Content field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) GetContentOk() (*string, bool) {
	if o == nil || o.Content == nil {
		return nil, false
	}
	return o.Content, true
}

// HasContent returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) HasContent() bool {
	return o != nil && o.Content != nil
}

// SetContent gets a reference to the given string and assigns it to the Content field.
func (o *SecurityAgentGuidanceUpdateAttributes) SetContent(v string) {
	o.Content = &v
}

// GetExpectedVersion returns the ExpectedVersion field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceUpdateAttributes) GetExpectedVersion() int64 {
	if o == nil || o.ExpectedVersion == nil {
		var ret int64
		return ret
	}
	return *o.ExpectedVersion
}

// GetExpectedVersionOk returns a tuple with the ExpectedVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) GetExpectedVersionOk() (*int64, bool) {
	if o == nil || o.ExpectedVersion == nil {
		return nil, false
	}
	return o.ExpectedVersion, true
}

// HasExpectedVersion returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) HasExpectedVersion() bool {
	return o != nil && o.ExpectedVersion != nil
}

// SetExpectedVersion gets a reference to the given int64 and assigns it to the ExpectedVersion field.
func (o *SecurityAgentGuidanceUpdateAttributes) SetExpectedVersion(v int64) {
	o.ExpectedVersion = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *SecurityAgentGuidanceUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceUpdateAttributes) GetStatus() SecurityAgentGuidanceStatus {
	if o == nil || o.Status == nil {
		var ret SecurityAgentGuidanceStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) GetStatusOk() (*SecurityAgentGuidanceStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given SecurityAgentGuidanceStatus and assigns it to the Status field.
func (o *SecurityAgentGuidanceUpdateAttributes) SetStatus(v SecurityAgentGuidanceStatus) {
	o.Status = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceUpdateAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceUpdateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentGuidanceUpdateAttributes) SetTags(v []string) {
	o.Tags = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGuidanceUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Content != nil {
		toSerialize["content"] = o.Content
	}
	if o.ExpectedVersion != nil {
		toSerialize["expected_version"] = o.ExpectedVersion
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGuidanceUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content         *string                      `json:"content,omitempty"`
		ExpectedVersion *int64                       `json:"expected_version,omitempty"`
		Name            *string                      `json:"name,omitempty"`
		Status          *SecurityAgentGuidanceStatus `json:"status,omitempty"`
		Tags            []string                     `json:"tags,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "expected_version", "name", "status", "tags"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Content = all.Content
	o.ExpectedVersion = all.ExpectedVersion
	o.Name = all.Name
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	o.Tags = all.Tags

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
