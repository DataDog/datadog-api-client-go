// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineArithmeticProcessor Use the arithmetic processor to add a new attribute (without spaces or special characters
// in the new attribute name) to an event with the result of the provided formula.
// This enables you to remap different time attributes with different units into a single attribute,
// or to compute operations on attributes within the same event.
//
// The formula can use parentheses and the basic arithmetic operators `-`, `+`, `*`, `/`.
//
// By default, the calculation is skipped if an attribute is missing.
// Set `is_replace_missing` to `true` to replace missing attribute values with 0.
// An attribute is missing if it is not found in the event attributes,
// or if it cannot be converted to a number.
//
// **Notes**:
//
// - The operator `-` needs to be space split in the formula as it can also be contained in attribute names.
// - If the target attribute already exists, it is overwritten by the result of the formula.
// - Results are rounded up to the 9th decimal.
type EventPipelineArithmeticProcessor struct {
	// Arithmetic operation between one or more event attributes.
	Expression string `json:"expression"`
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// If `true`, replaces all missing attributes in `expression` with `0`. If `false`,
	// skips the operation when an attribute is missing.
	IsReplaceMissing *bool `json:"is_replace_missing,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// Name of the attribute that contains the result of the arithmetic operation.
	Target string `json:"target"`
	// Type of arithmetic processor.
	Type EventPipelineArithmeticProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineArithmeticProcessor instantiates a new EventPipelineArithmeticProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineArithmeticProcessor(expression string, target string, typeVar EventPipelineArithmeticProcessorType) *EventPipelineArithmeticProcessor {
	this := EventPipelineArithmeticProcessor{}
	this.Expression = expression
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var isReplaceMissing bool = false
	this.IsReplaceMissing = &isReplaceMissing
	this.Target = target
	this.Type = typeVar
	return &this
}

// NewEventPipelineArithmeticProcessorWithDefaults instantiates a new EventPipelineArithmeticProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineArithmeticProcessorWithDefaults() *EventPipelineArithmeticProcessor {
	this := EventPipelineArithmeticProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var isReplaceMissing bool = false
	this.IsReplaceMissing = &isReplaceMissing
	var typeVar EventPipelineArithmeticProcessorType = EVENTPIPELINEARITHMETICPROCESSORTYPE_ARITHMETIC_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetExpression returns the Expression field value.
func (o *EventPipelineArithmeticProcessor) GetExpression() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Expression
}

// GetExpressionOk returns a tuple with the Expression field value
// and a boolean to check if the value has been set.
func (o *EventPipelineArithmeticProcessor) GetExpressionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Expression, true
}

// SetExpression sets field value.
func (o *EventPipelineArithmeticProcessor) SetExpression(v string) {
	o.Expression = v
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineArithmeticProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineArithmeticProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineArithmeticProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineArithmeticProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetIsReplaceMissing returns the IsReplaceMissing field value if set, zero value otherwise.
func (o *EventPipelineArithmeticProcessor) GetIsReplaceMissing() bool {
	if o == nil || o.IsReplaceMissing == nil {
		var ret bool
		return ret
	}
	return *o.IsReplaceMissing
}

// GetIsReplaceMissingOk returns a tuple with the IsReplaceMissing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineArithmeticProcessor) GetIsReplaceMissingOk() (*bool, bool) {
	if o == nil || o.IsReplaceMissing == nil {
		return nil, false
	}
	return o.IsReplaceMissing, true
}

// HasIsReplaceMissing returns a boolean if a field has been set.
func (o *EventPipelineArithmeticProcessor) HasIsReplaceMissing() bool {
	return o != nil && o.IsReplaceMissing != nil
}

// SetIsReplaceMissing gets a reference to the given bool and assigns it to the IsReplaceMissing field.
func (o *EventPipelineArithmeticProcessor) SetIsReplaceMissing(v bool) {
	o.IsReplaceMissing = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineArithmeticProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineArithmeticProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineArithmeticProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineArithmeticProcessor) SetName(v string) {
	o.Name = &v
}

// GetTarget returns the Target field value.
func (o *EventPipelineArithmeticProcessor) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *EventPipelineArithmeticProcessor) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *EventPipelineArithmeticProcessor) SetTarget(v string) {
	o.Target = v
}

// GetType returns the Type field value.
func (o *EventPipelineArithmeticProcessor) GetType() EventPipelineArithmeticProcessorType {
	if o == nil {
		var ret EventPipelineArithmeticProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineArithmeticProcessor) GetTypeOk() (*EventPipelineArithmeticProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineArithmeticProcessor) SetType(v EventPipelineArithmeticProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineArithmeticProcessor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["expression"] = o.Expression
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
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineArithmeticProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Expression       *string                               `json:"expression"`
		IsEnabled        *bool                                 `json:"is_enabled,omitempty"`
		IsReplaceMissing *bool                                 `json:"is_replace_missing,omitempty"`
		Name             *string                               `json:"name,omitempty"`
		Target           *string                               `json:"target"`
		Type             *EventPipelineArithmeticProcessorType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Expression == nil {
		return fmt.Errorf("required field expression missing")
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"expression", "is_enabled", "is_replace_missing", "name", "target", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Expression = *all.Expression
	o.IsEnabled = all.IsEnabled
	o.IsReplaceMissing = all.IsReplaceMissing
	o.Name = all.Name
	o.Target = *all.Target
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
