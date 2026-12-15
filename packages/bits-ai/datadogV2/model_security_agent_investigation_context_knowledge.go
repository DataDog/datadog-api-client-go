// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityAgentInvestigationContextKnowledge An entry of the organization's context knowledge.
type SecurityAgentInvestigationContextKnowledge struct {
	// The context knowledge.
	Content string `json:"content"`
	// How the entry applied to this investigation.
	Explanation *string `json:"explanation,omitempty"`
	// ID of the context knowledge entry.
	Id string `json:"id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentInvestigationContextKnowledge instantiates a new SecurityAgentInvestigationContextKnowledge object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentInvestigationContextKnowledge(content string, id string) *SecurityAgentInvestigationContextKnowledge {
	this := SecurityAgentInvestigationContextKnowledge{}
	this.Content = content
	this.Id = id
	return &this
}

// NewSecurityAgentInvestigationContextKnowledgeWithDefaults instantiates a new SecurityAgentInvestigationContextKnowledge object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentInvestigationContextKnowledgeWithDefaults() *SecurityAgentInvestigationContextKnowledge {
	this := SecurityAgentInvestigationContextKnowledge{}
	return &this
}

// GetContent returns the Content field value.
func (o *SecurityAgentInvestigationContextKnowledge) GetContent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Content
}

// GetContentOk returns a tuple with the Content field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationContextKnowledge) GetContentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Content, true
}

// SetContent sets field value.
func (o *SecurityAgentInvestigationContextKnowledge) SetContent(v string) {
	o.Content = v
}

// GetExplanation returns the Explanation field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationContextKnowledge) GetExplanation() string {
	if o == nil || o.Explanation == nil {
		var ret string
		return ret
	}
	return *o.Explanation
}

// GetExplanationOk returns a tuple with the Explanation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationContextKnowledge) GetExplanationOk() (*string, bool) {
	if o == nil || o.Explanation == nil {
		return nil, false
	}
	return o.Explanation, true
}

// HasExplanation returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationContextKnowledge) HasExplanation() bool {
	return o != nil && o.Explanation != nil
}

// SetExplanation gets a reference to the given string and assigns it to the Explanation field.
func (o *SecurityAgentInvestigationContextKnowledge) SetExplanation(v string) {
	o.Explanation = &v
}

// GetId returns the Id field value.
func (o *SecurityAgentInvestigationContextKnowledge) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationContextKnowledge) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *SecurityAgentInvestigationContextKnowledge) SetId(v string) {
	o.Id = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentInvestigationContextKnowledge) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["content"] = o.Content
	if o.Explanation != nil {
		toSerialize["explanation"] = o.Explanation
	}
	toSerialize["id"] = o.Id

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentInvestigationContextKnowledge) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Content     *string `json:"content"`
		Explanation *string `json:"explanation,omitempty"`
		Id          *string `json:"id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Content == nil {
		return fmt.Errorf("required field content missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"content", "explanation", "id"})
	} else {
		return err
	}
	o.Content = *all.Content
	o.Explanation = all.Explanation
	o.Id = *all.Id

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
