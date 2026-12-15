// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineStringBuilderProcessor Use the string builder processor to add a new attribute (without spaces or special characters)
// to an event with the result of the provided template.
// This enables aggregation of different attributes or raw strings into a single attribute.
//
// The template is defined by both raw text and blocks with the syntax `%{attribute_path}`.
//
// **Notes**:
//
//   - The processor only accepts attributes with values or an array of values in the blocks.
//   - If an attribute cannot be used (object or array of object),
//     it is replaced by an empty string or the entire operation is skipped depending on your selection.
//   - If the target attribute already exists, it is overwritten by the result of the template.
//   - Results of the template cannot exceed 256 characters.
type EventPipelineStringBuilderProcessor struct {
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// If `true`, replaces all missing attributes in `template` with an empty string.
	// If `false`, skips the operation when an attribute is missing.
	IsReplaceMissing *bool `json:"is_replace_missing,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// The name of the attribute that contains the result of the template.
	Target string `json:"target"`
	// A formula with one or more attributes and raw text. At most 256 characters.
	Template string `json:"template"`
	// Type of string builder processor.
	Type EventPipelineStringBuilderProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineStringBuilderProcessor instantiates a new EventPipelineStringBuilderProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineStringBuilderProcessor(target string, template string, typeVar EventPipelineStringBuilderProcessorType) *EventPipelineStringBuilderProcessor {
	this := EventPipelineStringBuilderProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var isReplaceMissing bool = false
	this.IsReplaceMissing = &isReplaceMissing
	this.Target = target
	this.Template = template
	this.Type = typeVar
	return &this
}

// NewEventPipelineStringBuilderProcessorWithDefaults instantiates a new EventPipelineStringBuilderProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineStringBuilderProcessorWithDefaults() *EventPipelineStringBuilderProcessor {
	this := EventPipelineStringBuilderProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var isReplaceMissing bool = false
	this.IsReplaceMissing = &isReplaceMissing
	var typeVar EventPipelineStringBuilderProcessorType = EVENTPIPELINESTRINGBUILDERPROCESSORTYPE_STRING_BUILDER_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineStringBuilderProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineStringBuilderProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineStringBuilderProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineStringBuilderProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetIsReplaceMissing returns the IsReplaceMissing field value if set, zero value otherwise.
func (o *EventPipelineStringBuilderProcessor) GetIsReplaceMissing() bool {
	if o == nil || o.IsReplaceMissing == nil {
		var ret bool
		return ret
	}
	return *o.IsReplaceMissing
}

// GetIsReplaceMissingOk returns a tuple with the IsReplaceMissing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineStringBuilderProcessor) GetIsReplaceMissingOk() (*bool, bool) {
	if o == nil || o.IsReplaceMissing == nil {
		return nil, false
	}
	return o.IsReplaceMissing, true
}

// HasIsReplaceMissing returns a boolean if a field has been set.
func (o *EventPipelineStringBuilderProcessor) HasIsReplaceMissing() bool {
	return o != nil && o.IsReplaceMissing != nil
}

// SetIsReplaceMissing gets a reference to the given bool and assigns it to the IsReplaceMissing field.
func (o *EventPipelineStringBuilderProcessor) SetIsReplaceMissing(v bool) {
	o.IsReplaceMissing = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineStringBuilderProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineStringBuilderProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineStringBuilderProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineStringBuilderProcessor) SetName(v string) {
	o.Name = &v
}

// GetTarget returns the Target field value.
func (o *EventPipelineStringBuilderProcessor) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *EventPipelineStringBuilderProcessor) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *EventPipelineStringBuilderProcessor) SetTarget(v string) {
	o.Target = v
}

// GetTemplate returns the Template field value.
func (o *EventPipelineStringBuilderProcessor) GetTemplate() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Template
}

// GetTemplateOk returns a tuple with the Template field value
// and a boolean to check if the value has been set.
func (o *EventPipelineStringBuilderProcessor) GetTemplateOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Template, true
}

// SetTemplate sets field value.
func (o *EventPipelineStringBuilderProcessor) SetTemplate(v string) {
	o.Template = v
}

// GetType returns the Type field value.
func (o *EventPipelineStringBuilderProcessor) GetType() EventPipelineStringBuilderProcessorType {
	if o == nil {
		var ret EventPipelineStringBuilderProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineStringBuilderProcessor) GetTypeOk() (*EventPipelineStringBuilderProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineStringBuilderProcessor) SetType(v EventPipelineStringBuilderProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineStringBuilderProcessor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.IsEnabled != nil {
		toSerialize["is_enabled"] = o.IsEnabled
	}
	if o.IsReplaceMissing != nil {
		toSerialize["is_replace_missing"] = o.IsReplaceMissing
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	toSerialize["target"] = o.Target
	toSerialize["template"] = o.Template
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineStringBuilderProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsEnabled        *bool                                    `json:"is_enabled,omitempty"`
		IsReplaceMissing *bool                                    `json:"is_replace_missing,omitempty"`
		Name             *string                                  `json:"name,omitempty"`
		Target           *string                                  `json:"target"`
		Template         *string                                  `json:"template"`
		Type             *EventPipelineStringBuilderProcessorType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}
	if all.Template == nil {
		return fmt.Errorf("required field template missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_enabled", "is_replace_missing", "name", "target", "template", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsEnabled = all.IsEnabled
	o.IsReplaceMissing = all.IsReplaceMissing
	o.Name = all.Name
	o.Target = *all.Target
	o.Template = *all.Template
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
