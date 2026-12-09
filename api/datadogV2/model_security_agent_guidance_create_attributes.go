// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceCreateAttributes Attributes for creating a guidance entry.
type SecurityAgentGuidanceCreateAttributes struct {
	// Guidance instructions or playbook content (maximum 30,000 Unicode characters).
	Content string `json:"content"`
	// Unique name of the guidance entry (maximum 200 bytes).
	Name string `json:"name"`
	// Status of a guidance entry (`enabled` or `disabled`).
	Status *SecurityAgentGuidanceStatus `json:"status,omitempty"`
	// Optional signal-tag scopes (`key:value` or `key:*`, up to 20 tags, 60 bytes each), stored in lowercase. Omit or pass an empty array for unscoped guidance (maximum 5 enabled unscoped entries per organization).
	Tags []string `json:"tags,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGuidanceCreateAttributes instantiates a new SecurityAgentGuidanceCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGuidanceCreateAttributes(content string, name string) *SecurityAgentGuidanceCreateAttributes {
	this := SecurityAgentGuidanceCreateAttributes{}
	this.Content = content
	this.Name = name
	var status SecurityAgentGuidanceStatus = SECURITYAGENTGUIDANCESTATUS_ENABLED
	this.Status = &status
	return &this
}

// NewSecurityAgentGuidanceCreateAttributesWithDefaults instantiates a new SecurityAgentGuidanceCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGuidanceCreateAttributesWithDefaults() *SecurityAgentGuidanceCreateAttributes {
	this := SecurityAgentGuidanceCreateAttributes{}
	var status SecurityAgentGuidanceStatus = SECURITYAGENTGUIDANCESTATUS_ENABLED
	this.Status = &status
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentGuidanceCreateAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceCreateAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentGuidanceCreateAttributes) SetContent(v string) {
	o.Content = v
}

// GetName returns the Name field value.
func (o *SecurityAgentGuidanceCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityAgentGuidanceCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceCreateAttributes) GetStatus() SecurityAgentGuidanceStatus {
	if o == nil || o.Status == nil {
		var ret SecurityAgentGuidanceStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceCreateAttributes) GetStatusOk() (*SecurityAgentGuidanceStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceCreateAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given SecurityAgentGuidanceStatus and assigns it to the Status field.
func (o *SecurityAgentGuidanceCreateAttributes) SetStatus(v SecurityAgentGuidanceStatus) {
	o.Status = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *SecurityAgentGuidanceCreateAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentGuidanceCreateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *SecurityAgentGuidanceCreateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *SecurityAgentGuidanceCreateAttributes) SetTags(v []string) {
	o.Tags = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGuidanceCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["content"] = o.Content
	toSerialize["name"] = o.Name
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
func (o *SecurityAgentGuidanceCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content *string                      `json:"content"`
		Name    *string                      `json:"name"`
		Status  *SecurityAgentGuidanceStatus `json:"status,omitempty"`
		Tags    []string                     `json:"tags,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "name", "status", "tags"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Content = *all.Content
	o.Name = *all.Name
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
