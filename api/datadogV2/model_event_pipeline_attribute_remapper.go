// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineAttributeRemapper The remapper processor remaps any source attribute(s) or tag to another target attribute or tag.
// The target tag or attribute name cannot contain `:` or `,`.
type EventPipelineAttributeRemapper struct {
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// Whether to override the target element if it's already set.
	OverrideOnConflict *bool `json:"override_on_conflict,omitempty"`
	// Remove or preserve the remapped source element.
	PreserveSource *bool `json:"preserve_source,omitempty"`
	// Defines if the sources are from event `attribute` or `tag`.
	SourceType *string `json:"source_type,omitempty"`
	// Array of source attributes.
	Sources []string `json:"sources"`
	// Final attribute or tag name to remap the sources to.
	Target string `json:"target"`
	// If the `target_type` of the remapper is `attribute`, try to cast the value to a new specific type.
	// If the cast is not possible, the original type is kept. `string`, `integer`, or `double` are the possible types.
	// If the `target_type` is `tag`, this parameter may not be specified.
	TargetFormat *EventPipelineAttributeRemapperTargetFormat `json:"target_format,omitempty"`
	// Defines if the final attribute or tag name is from event `attribute` or `tag`.
	TargetType *string `json:"target_type,omitempty"`
	// Type of attribute remapper.
	Type EventPipelineAttributeRemapperType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineAttributeRemapper instantiates a new EventPipelineAttributeRemapper object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineAttributeRemapper(sources []string, target string, typeVar EventPipelineAttributeRemapperType) *EventPipelineAttributeRemapper {
	this := EventPipelineAttributeRemapper{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var overrideOnConflict bool = false
	this.OverrideOnConflict = &overrideOnConflict
	var preserveSource bool = false
	this.PreserveSource = &preserveSource
	var sourceType string = "attribute"
	this.SourceType = &sourceType
	this.Sources = sources
	this.Target = target
	var targetType string = "attribute"
	this.TargetType = &targetType
	this.Type = typeVar
	return &this
}

// NewEventPipelineAttributeRemapperWithDefaults instantiates a new EventPipelineAttributeRemapper object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineAttributeRemapperWithDefaults() *EventPipelineAttributeRemapper {
	this := EventPipelineAttributeRemapper{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var overrideOnConflict bool = false
	this.OverrideOnConflict = &overrideOnConflict
	var preserveSource bool = false
	this.PreserveSource = &preserveSource
	var sourceType string = "attribute"
	this.SourceType = &sourceType
	var targetType string = "attribute"
	this.TargetType = &targetType
	var typeVar EventPipelineAttributeRemapperType = EVENTPIPELINEATTRIBUTEREMAPPERTYPE_ATTRIBUTE_REMAPPER
	this.Type = typeVar
	return &this
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineAttributeRemapper) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineAttributeRemapper) SetName(v string) {
	o.Name = &v
}

// GetOverrideOnConflict returns the OverrideOnConflict field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetOverrideOnConflict() bool {
	if o == nil || o.OverrideOnConflict == nil {
		var ret bool
		return ret
	}
	return *o.OverrideOnConflict
}

// GetOverrideOnConflictOk returns a tuple with the OverrideOnConflict field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetOverrideOnConflictOk() (*bool, bool) {
	if o == nil || o.OverrideOnConflict == nil {
		return nil, false
	}
	return o.OverrideOnConflict, true
}

// HasOverrideOnConflict returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasOverrideOnConflict() bool {
	return o != nil && o.OverrideOnConflict != nil
}

// SetOverrideOnConflict gets a reference to the given bool and assigns it to the OverrideOnConflict field.
func (o *EventPipelineAttributeRemapper) SetOverrideOnConflict(v bool) {
	o.OverrideOnConflict = &v
}

// GetPreserveSource returns the PreserveSource field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetPreserveSource() bool {
	if o == nil || o.PreserveSource == nil {
		var ret bool
		return ret
	}
	return *o.PreserveSource
}

// GetPreserveSourceOk returns a tuple with the PreserveSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetPreserveSourceOk() (*bool, bool) {
	if o == nil || o.PreserveSource == nil {
		return nil, false
	}
	return o.PreserveSource, true
}

// HasPreserveSource returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasPreserveSource() bool {
	return o != nil && o.PreserveSource != nil
}

// SetPreserveSource gets a reference to the given bool and assigns it to the PreserveSource field.
func (o *EventPipelineAttributeRemapper) SetPreserveSource(v bool) {
	o.PreserveSource = &v
}

// GetSourceType returns the SourceType field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetSourceType() string {
	if o == nil || o.SourceType == nil {
		var ret string
		return ret
	}
	return *o.SourceType
}

// GetSourceTypeOk returns a tuple with the SourceType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetSourceTypeOk() (*string, bool) {
	if o == nil || o.SourceType == nil {
		return nil, false
	}
	return o.SourceType, true
}

// HasSourceType returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasSourceType() bool {
	return o != nil && o.SourceType != nil
}

// SetSourceType gets a reference to the given string and assigns it to the SourceType field.
func (o *EventPipelineAttributeRemapper) SetSourceType(v string) {
	o.SourceType = &v
}

// GetSources returns the Sources field value.
func (o *EventPipelineAttributeRemapper) GetSources() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Sources
}

// GetSourcesOk returns a tuple with the Sources field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetSourcesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Sources, true
}

// SetSources sets field value.
func (o *EventPipelineAttributeRemapper) SetSources(v []string) {
	o.Sources = v
}

// GetTarget returns the Target field value.
func (o *EventPipelineAttributeRemapper) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *EventPipelineAttributeRemapper) SetTarget(v string) {
	o.Target = v
}

// GetTargetFormat returns the TargetFormat field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetTargetFormat() EventPipelineAttributeRemapperTargetFormat {
	if o == nil || o.TargetFormat == nil {
		var ret EventPipelineAttributeRemapperTargetFormat
		return ret
	}
	return *o.TargetFormat
}

// GetTargetFormatOk returns a tuple with the TargetFormat field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetTargetFormatOk() (*EventPipelineAttributeRemapperTargetFormat, bool) {
	if o == nil || o.TargetFormat == nil {
		return nil, false
	}
	return o.TargetFormat, true
}

// HasTargetFormat returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasTargetFormat() bool {
	return o != nil && o.TargetFormat != nil
}

// SetTargetFormat gets a reference to the given EventPipelineAttributeRemapperTargetFormat and assigns it to the TargetFormat field.
func (o *EventPipelineAttributeRemapper) SetTargetFormat(v EventPipelineAttributeRemapperTargetFormat) {
	o.TargetFormat = &v
}

// GetTargetType returns the TargetType field value if set, zero value otherwise.
func (o *EventPipelineAttributeRemapper) GetTargetType() string {
	if o == nil || o.TargetType == nil {
		var ret string
		return ret
	}
	return *o.TargetType
}

// GetTargetTypeOk returns a tuple with the TargetType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetTargetTypeOk() (*string, bool) {
	if o == nil || o.TargetType == nil {
		return nil, false
	}
	return o.TargetType, true
}

// HasTargetType returns a boolean if a field has been set.
func (o *EventPipelineAttributeRemapper) HasTargetType() bool {
	return o != nil && o.TargetType != nil
}

// SetTargetType gets a reference to the given string and assigns it to the TargetType field.
func (o *EventPipelineAttributeRemapper) SetTargetType(v string) {
	o.TargetType = &v
}

// GetType returns the Type field value.
func (o *EventPipelineAttributeRemapper) GetType() EventPipelineAttributeRemapperType {
	if o == nil {
		var ret EventPipelineAttributeRemapperType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributeRemapper) GetTypeOk() (*EventPipelineAttributeRemapperType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineAttributeRemapper) SetType(v EventPipelineAttributeRemapperType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineAttributeRemapper) MarshalJSON() ([]byte, error) {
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
	if o.OverrideOnConflict != nil {
		toSerialize["override_on_conflict"] = o.OverrideOnConflict
	}
	if o.PreserveSource != nil {
		toSerialize["preserve_source"] = o.PreserveSource
	}
	if o.SourceType != nil {
		toSerialize["source_type"] = o.SourceType
	}
	toSerialize["sources"] = o.Sources
	toSerialize["target"] = o.Target
	if o.TargetFormat != nil {
		toSerialize["target_format"] = o.TargetFormat
	}
	if o.TargetType != nil {
		toSerialize["target_type"] = o.TargetType
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineAttributeRemapper) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsEnabled          *bool                                       `json:"is_enabled,omitempty"`
		Name               *string                                     `json:"name,omitempty"`
		OverrideOnConflict *bool                                       `json:"override_on_conflict,omitempty"`
		PreserveSource     *bool                                       `json:"preserve_source,omitempty"`
		SourceType         *string                                     `json:"source_type,omitempty"`
		Sources            *[]string                                   `json:"sources"`
		Target             *string                                     `json:"target"`
		TargetFormat       *EventPipelineAttributeRemapperTargetFormat `json:"target_format,omitempty"`
		TargetType         *string                                     `json:"target_type,omitempty"`
		Type               *EventPipelineAttributeRemapperType         `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Sources == nil {
		return fmt.Errorf("required field sources missing")
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_enabled", "name", "override_on_conflict", "preserve_source", "source_type", "sources", "target", "target_format", "target_type", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsEnabled = all.IsEnabled
	o.Name = all.Name
	o.OverrideOnConflict = all.OverrideOnConflict
	o.PreserveSource = all.PreserveSource
	o.SourceType = all.SourceType
	o.Sources = *all.Sources
	o.Target = *all.Target
	if all.TargetFormat != nil && !all.TargetFormat.IsValid() {
		hasInvalidField = true
	} else {
		o.TargetFormat = all.TargetFormat
	}
	o.TargetType = all.TargetType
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
