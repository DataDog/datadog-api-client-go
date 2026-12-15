// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// PostmortemCellDefinition Definition of a postmortem Markdown cell
type PostmortemCellDefinition struct {
	// The content of the cell in Markdown format
	Text string `json:"text"`
	// The type of the postmortem cell's content.
	Type PostmortemCellDefinitionType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewPostmortemCellDefinition instantiates a new PostmortemCellDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewPostmortemCellDefinition(text string, typeVar PostmortemCellDefinitionType) *PostmortemCellDefinition {
	this := PostmortemCellDefinition{}
	this.Text = text
	this.Type = typeVar
	return &this
}

// NewPostmortemCellDefinitionWithDefaults instantiates a new PostmortemCellDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewPostmortemCellDefinitionWithDefaults() *PostmortemCellDefinition {
	this := PostmortemCellDefinition{}
	var typeVar PostmortemCellDefinitionType = POSTMORTEMCELLDEFINITIONTYPE_MARKDOWN
	this.Type = typeVar
	return &this
}

// GetText returns the Text field value.
func (o *PostmortemCellDefinition) GetText() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Text
}

// GetTextOk returns a tuple with the Text field value
// and a boolean to check if the value has been set.
func (o *PostmortemCellDefinition) GetTextOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Text, true
}

// SetText sets field value.
func (o *PostmortemCellDefinition) SetText(v string) {
	o.Text = v
}

// GetType returns the Type field value.
func (o *PostmortemCellDefinition) GetType() PostmortemCellDefinitionType {
	if o == nil {
		var ret PostmortemCellDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *PostmortemCellDefinition) GetTypeOk() (*PostmortemCellDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *PostmortemCellDefinition) SetType(v PostmortemCellDefinitionType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o PostmortemCellDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["text"] = o.Text
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *PostmortemCellDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Text *string                       `json:"text"`
		Type *PostmortemCellDefinitionType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Text == nil {
		return fmt.Errorf("required field text missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"text", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Text = *all.Text
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
