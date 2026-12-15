// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeUpdateAttributes Attributes to replace the global knowledge, shown as General Org Context in Datadog.
type SecurityAgentGlobalKnowledgeUpdateAttributes struct {
	// The new document, at most 10000 characters. An empty string clears it. Content that another org context
	// entry already has, including one awaiting review in Datadog, returns `409`.
	Content string `json:"content"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGlobalKnowledgeUpdateAttributes instantiates a new SecurityAgentGlobalKnowledgeUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGlobalKnowledgeUpdateAttributes(content string) *SecurityAgentGlobalKnowledgeUpdateAttributes {
	this := SecurityAgentGlobalKnowledgeUpdateAttributes{}
	this.Content = content
	return &this
}

// NewSecurityAgentGlobalKnowledgeUpdateAttributesWithDefaults instantiates a new SecurityAgentGlobalKnowledgeUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGlobalKnowledgeUpdateAttributesWithDefaults() *SecurityAgentGlobalKnowledgeUpdateAttributes {
	this := SecurityAgentGlobalKnowledgeUpdateAttributes{}
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentGlobalKnowledgeUpdateAttributes) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeUpdateAttributes) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentGlobalKnowledgeUpdateAttributes) SetContent(v string) {
	o.Content = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGlobalKnowledgeUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["content"] = o.Content

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGlobalKnowledgeUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content *string `json:"content"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content"})
	} else {
		return err
	}
	o.Content = *all.Content

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
