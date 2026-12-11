// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineVrlProcessor Use the VRL processor to transform events with a [Vector Remap Language (VRL)](https://vector.dev/docs/reference/vrl/) program.
// The script runs against each event that matches the pipeline filter and can read, add,
// modify, or remove event attributes.
//
// **Notes**:
//
//   - The VRL processor is available only to organizations that have it enabled.
//     Other organizations receive a `400` response when they send a pipeline that contains it.
//   - The script is compiled when the pipeline is saved. The API returns a `400` response if the script
//     does not compile, or if it writes to or deletes reserved event fields.
type EventPipelineVrlProcessor struct {
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// The Vector Remap Language (VRL) program to run against each matching event.
	// The script must contain at least one non-blank character and can be at most 9,997 bytes when UTF-8 encoded.
	Script string `json:"script"`
	// Type of VRL processor.
	Type EventPipelineVrlProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineVrlProcessor instantiates a new EventPipelineVrlProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineVrlProcessor(script string, typeVar EventPipelineVrlProcessorType) *EventPipelineVrlProcessor {
	this := EventPipelineVrlProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	this.Script = script
	this.Type = typeVar
	return &this
}

// NewEventPipelineVrlProcessorWithDefaults instantiates a new EventPipelineVrlProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineVrlProcessorWithDefaults() *EventPipelineVrlProcessor {
	this := EventPipelineVrlProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var typeVar EventPipelineVrlProcessorType = EVENTPIPELINEVRLPROCESSORTYPE_VRL_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineVrlProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineVrlProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineVrlProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineVrlProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineVrlProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineVrlProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineVrlProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineVrlProcessor) SetName(v string) {
	o.Name = &v
}

// GetScript returns the Script field value.
func (o *EventPipelineVrlProcessor) GetScript() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Script
}

// GetScriptOk returns a tuple with the Script field value
// and a boolean to check if the value has been set.
func (o *EventPipelineVrlProcessor) GetScriptOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Script, true
}

// SetScript sets field value.
func (o *EventPipelineVrlProcessor) SetScript(v string) {
	o.Script = v
}

// GetType returns the Type field value.
func (o *EventPipelineVrlProcessor) GetType() EventPipelineVrlProcessorType {
	if o == nil {
		var ret EventPipelineVrlProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineVrlProcessor) GetTypeOk() (*EventPipelineVrlProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineVrlProcessor) SetType(v EventPipelineVrlProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineVrlProcessor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.IsEnabled != nil {
		toSerialize["is_enabled"] = o.IsEnabled
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	toSerialize["script"] = o.Script
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineVrlProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsEnabled *bool                          `json:"is_enabled,omitempty"`
		Name      *string                        `json:"name,omitempty"`
		Script    *string                        `json:"script"`
		Type      *EventPipelineVrlProcessorType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Script == nil {
		return fmt.Errorf("required field script missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_enabled", "name", "script", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsEnabled = all.IsEnabled
	o.Name = all.Name
	o.Script = *all.Script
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
