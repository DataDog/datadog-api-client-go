// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineLookupProcessor Use the lookup processor to define a mapping between an event attribute
// and a human readable value saved in the processor's mapping table.
// For example, you can use the lookup processor to map an internal service ID
// into a human readable service name.
type EventPipelineLookupProcessor struct {
	// Value to set the target attribute if the source value is not found in the list.
	DefaultLookup *string `json:"default_lookup,omitempty"`
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Mapping table of values for the source attribute and their associated target attribute values,
	// formatted as `["source_key1,target_value1", "source_key2,target_value2"]`.
	LookupTable []string `json:"lookup_table"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// Source attribute used to perform the lookup.
	Source string `json:"source"`
	// Name of the attribute that contains the corresponding value in the mapping list
	// or the `default_lookup` if not found in the mapping list.
	Target string `json:"target"`
	// Type of lookup processor.
	Type EventPipelineLookupProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineLookupProcessor instantiates a new EventPipelineLookupProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineLookupProcessor(lookupTable []string, source string, target string, typeVar EventPipelineLookupProcessorType) *EventPipelineLookupProcessor {
	this := EventPipelineLookupProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	this.LookupTable = lookupTable
	this.Source = source
	this.Target = target
	this.Type = typeVar
	return &this
}

// NewEventPipelineLookupProcessorWithDefaults instantiates a new EventPipelineLookupProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineLookupProcessorWithDefaults() *EventPipelineLookupProcessor {
	this := EventPipelineLookupProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var typeVar EventPipelineLookupProcessorType = EVENTPIPELINELOOKUPPROCESSORTYPE_LOOKUP_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetDefaultLookup returns the DefaultLookup field value if set, zero value otherwise.
func (o *EventPipelineLookupProcessor) GetDefaultLookup() string {
	if o == nil || o.DefaultLookup == nil {
		var ret string
		return ret
	}
	return *o.DefaultLookup
}

// GetDefaultLookupOk returns a tuple with the DefaultLookup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetDefaultLookupOk() (*string, bool) {
	if o == nil || o.DefaultLookup == nil {
		return nil, false
	}
	return o.DefaultLookup, true
}

// HasDefaultLookup returns a boolean if a field has been set.
func (o *EventPipelineLookupProcessor) HasDefaultLookup() bool {
	return o != nil && o.DefaultLookup != nil
}

// SetDefaultLookup gets a reference to the given string and assigns it to the DefaultLookup field.
func (o *EventPipelineLookupProcessor) SetDefaultLookup(v string) {
	o.DefaultLookup = &v
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineLookupProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineLookupProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineLookupProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetLookupTable returns the LookupTable field value.
func (o *EventPipelineLookupProcessor) GetLookupTable() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.LookupTable
}

// GetLookupTableOk returns a tuple with the LookupTable field value
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetLookupTableOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LookupTable, true
}

// SetLookupTable sets field value.
func (o *EventPipelineLookupProcessor) SetLookupTable(v []string) {
	o.LookupTable = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineLookupProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineLookupProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineLookupProcessor) SetName(v string) {
	o.Name = &v
}

// GetSource returns the Source field value.
func (o *EventPipelineLookupProcessor) GetSource() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetSourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *EventPipelineLookupProcessor) SetSource(v string) {
	o.Source = v
}

// GetTarget returns the Target field value.
func (o *EventPipelineLookupProcessor) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *EventPipelineLookupProcessor) SetTarget(v string) {
	o.Target = v
}

// GetType returns the Type field value.
func (o *EventPipelineLookupProcessor) GetType() EventPipelineLookupProcessorType {
	if o == nil {
		var ret EventPipelineLookupProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineLookupProcessor) GetTypeOk() (*EventPipelineLookupProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineLookupProcessor) SetType(v EventPipelineLookupProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineLookupProcessor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DefaultLookup != nil {
		toSerialize["default_lookup"] = o.DefaultLookup
	}
	if o.IsEnabled != nil {
		toSerialize["is_enabled"] = o.IsEnabled
	}
	toSerialize["lookup_table"] = o.LookupTable
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	toSerialize["source"] = o.Source
	toSerialize["target"] = o.Target
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineLookupProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DefaultLookup *string                           `json:"default_lookup,omitempty"`
		IsEnabled     *bool                             `json:"is_enabled,omitempty"`
		LookupTable   *[]string                         `json:"lookup_table"`
		Name          *string                           `json:"name,omitempty"`
		Source        *string                           `json:"source"`
		Target        *string                           `json:"target"`
		Type          *EventPipelineLookupProcessorType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.LookupTable == nil {
		return fmt.Errorf("required field lookup_table missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"default_lookup", "is_enabled", "lookup_table", "name", "source", "target", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.DefaultLookup = all.DefaultLookup
	o.IsEnabled = all.IsEnabled
	o.LookupTable = *all.LookupTable
	o.Name = all.Name
	o.Source = *all.Source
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
