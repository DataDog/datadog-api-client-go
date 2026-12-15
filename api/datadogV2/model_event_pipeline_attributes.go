// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineAttributes Attributes of an event pipeline.
type EventPipelineAttributes struct {
	// A description of the pipeline.
	Description string `json:"description"`
	// Filter that selects the events a pipeline or category applies to.
	Filter EventPipelineFilter `json:"filter"`
	// Whether or not the pipeline is enabled.
	IsEnabled bool `json:"is_enabled"`
	// Whether the pipeline is a read-only integration pipeline managed by Datadog.
	// Read-only pipelines can be reordered, but updating or deleting them returns 403.
	IsReadOnly bool `json:"is_read_only"`
	// Name of the pipeline.
	Name string `json:"name"`
	// Ordered list of processors in this pipeline. Processors run in the order listed.
	Processors []EventPipelineProcessor `json:"processors"`
	// A list of tags associated with the pipeline.
	Tags []string `json:"tags"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineAttributes instantiates a new EventPipelineAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineAttributes(description string, filter EventPipelineFilter, isEnabled bool, isReadOnly bool, name string, processors []EventPipelineProcessor, tags []string) *EventPipelineAttributes {
	this := EventPipelineAttributes{}
	this.Description = description
	this.Filter = filter
	this.IsEnabled = isEnabled
	this.IsReadOnly = isReadOnly
	this.Name = name
	this.Processors = processors
	this.Tags = tags
	return &this
}

// NewEventPipelineAttributesWithDefaults instantiates a new EventPipelineAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineAttributesWithDefaults() *EventPipelineAttributes {
	this := EventPipelineAttributes{}
	return &this
}

// GetDescription returns the Description field value.
func (o *EventPipelineAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *EventPipelineAttributes) SetDescription(v string) {
	o.Description = v
}

// GetFilter returns the Filter field value.
func (o *EventPipelineAttributes) GetFilter() EventPipelineFilter {
	if o == nil {
		var ret EventPipelineFilter
		return ret
	}
	return o.Filter
}

// GetFilterOk returns a tuple with the Filter field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetFilterOk() (*EventPipelineFilter, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Filter, true
}

// SetFilter sets field value.
func (o *EventPipelineAttributes) SetFilter(v EventPipelineFilter) {
	o.Filter = v
}

// GetIsEnabled returns the IsEnabled field value.
func (o *EventPipelineAttributes) GetIsEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetIsEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsEnabled, true
}

// SetIsEnabled sets field value.
func (o *EventPipelineAttributes) SetIsEnabled(v bool) {
	o.IsEnabled = v
}

// GetIsReadOnly returns the IsReadOnly field value.
func (o *EventPipelineAttributes) GetIsReadOnly() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsReadOnly
}

// GetIsReadOnlyOk returns a tuple with the IsReadOnly field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetIsReadOnlyOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsReadOnly, true
}

// SetIsReadOnly sets field value.
func (o *EventPipelineAttributes) SetIsReadOnly(v bool) {
	o.IsReadOnly = v
}

// GetName returns the Name field value.
func (o *EventPipelineAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *EventPipelineAttributes) SetName(v string) {
	o.Name = v
}

// GetProcessors returns the Processors field value.
func (o *EventPipelineAttributes) GetProcessors() []EventPipelineProcessor {
	if o == nil {
		var ret []EventPipelineProcessor
		return ret
	}
	return o.Processors
}

// GetProcessorsOk returns a tuple with the Processors field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetProcessorsOk() (*[]EventPipelineProcessor, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Processors, true
}

// SetProcessors sets field value.
func (o *EventPipelineAttributes) SetProcessors(v []EventPipelineProcessor) {
	o.Processors = v
}

// GetTags returns the Tags field value.
func (o *EventPipelineAttributes) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *EventPipelineAttributes) SetTags(v []string) {
	o.Tags = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["description"] = o.Description
	toSerialize["filter"] = o.Filter
	toSerialize["is_enabled"] = o.IsEnabled
	toSerialize["is_read_only"] = o.IsReadOnly
	toSerialize["name"] = o.Name
	toSerialize["processors"] = o.Processors
	toSerialize["tags"] = o.Tags

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                   `json:"description"`
		Filter      *EventPipelineFilter      `json:"filter"`
		IsEnabled   *bool                     `json:"is_enabled"`
		IsReadOnly  *bool                     `json:"is_read_only"`
		Name        *string                   `json:"name"`
		Processors  *[]EventPipelineProcessor `json:"processors"`
		Tags        *[]string                 `json:"tags"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.Filter == nil {
		return fmt.Errorf("required field filter missing")
	}
	if all.IsEnabled == nil {
		return fmt.Errorf("required field is_enabled missing")
	}
	if all.IsReadOnly == nil {
		return fmt.Errorf("required field is_read_only missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Processors == nil {
		return fmt.Errorf("required field processors missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "filter", "is_enabled", "is_read_only", "name", "processors", "tags"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = *all.Description
	if all.Filter.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Filter = *all.Filter
	o.IsEnabled = *all.IsEnabled
	o.IsReadOnly = *all.IsReadOnly
	o.Name = *all.Name
	o.Processors = *all.Processors
	o.Tags = *all.Tags

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
