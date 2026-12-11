// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineAggregationKeyProcessor Use the aggregation key processor to set the aggregation key of an event, which groups related events
// together, from the values of up to five event attributes or tags.
//
// **Notes**:
//
// - The values of the sources are sorted, joined and hashed, so the order of the sources does not matter.
// - When none of the sources has a value, the event is left unchanged.
// - The event's source is added to the key unless `@evt.source_id` is one of the sources.
// - Alert events are skipped.
type EventPipelineAggregationKeyProcessor struct {
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// If `true`, replaces an aggregation key the event already has.
	// If `false`, leaves events that already have an aggregation key unchanged.
	OverwriteExisting *bool `json:"overwrite_existing,omitempty"`
	// Event attributes and tags whose values are hashed into the aggregation key.
	// Prefix a value with `@` to use an event attribute (for example `@check.name`);
	// any other value is a tag key (for example `host`). Between 1 and 5 sources are accepted.
	Sources []string `json:"sources"`
	// Type of aggregation key processor.
	Type EventPipelineAggregationKeyProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineAggregationKeyProcessor instantiates a new EventPipelineAggregationKeyProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineAggregationKeyProcessor(sources []string, typeVar EventPipelineAggregationKeyProcessorType) *EventPipelineAggregationKeyProcessor {
	this := EventPipelineAggregationKeyProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var overwriteExisting bool = false
	this.OverwriteExisting = &overwriteExisting
	this.Sources = sources
	this.Type = typeVar
	return &this
}

// NewEventPipelineAggregationKeyProcessorWithDefaults instantiates a new EventPipelineAggregationKeyProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineAggregationKeyProcessorWithDefaults() *EventPipelineAggregationKeyProcessor {
	this := EventPipelineAggregationKeyProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var overwriteExisting bool = false
	this.OverwriteExisting = &overwriteExisting
	var typeVar EventPipelineAggregationKeyProcessorType = EVENTPIPELINEAGGREGATIONKEYPROCESSORTYPE_AGGREGATION_KEY_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineAggregationKeyProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAggregationKeyProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineAggregationKeyProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineAggregationKeyProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineAggregationKeyProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAggregationKeyProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineAggregationKeyProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineAggregationKeyProcessor) SetName(v string) {
	o.Name = &v
}

// GetOverwriteExisting returns the OverwriteExisting field value if set, zero value otherwise.
func (o *EventPipelineAggregationKeyProcessor) GetOverwriteExisting() bool {
	if o == nil || o.OverwriteExisting == nil {
		var ret bool
		return ret
	}
	return *o.OverwriteExisting
}

// GetOverwriteExistingOk returns a tuple with the OverwriteExisting field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineAggregationKeyProcessor) GetOverwriteExistingOk() (*bool, bool) {
	if o == nil || o.OverwriteExisting == nil {
		return nil, false
	}
	return o.OverwriteExisting, true
}

// HasOverwriteExisting returns a boolean if a field has been set.
func (o *EventPipelineAggregationKeyProcessor) HasOverwriteExisting() bool {
	return o != nil && o.OverwriteExisting != nil
}

// SetOverwriteExisting gets a reference to the given bool and assigns it to the OverwriteExisting field.
func (o *EventPipelineAggregationKeyProcessor) SetOverwriteExisting(v bool) {
	o.OverwriteExisting = &v
}

// GetSources returns the Sources field value.
func (o *EventPipelineAggregationKeyProcessor) GetSources() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Sources
}

// GetSourcesOk returns a tuple with the Sources field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAggregationKeyProcessor) GetSourcesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Sources, true
}

// SetSources sets field value.
func (o *EventPipelineAggregationKeyProcessor) SetSources(v []string) {
	o.Sources = v
}

// GetType returns the Type field value.
func (o *EventPipelineAggregationKeyProcessor) GetType() EventPipelineAggregationKeyProcessorType {
	if o == nil {
		var ret EventPipelineAggregationKeyProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineAggregationKeyProcessor) GetTypeOk() (*EventPipelineAggregationKeyProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineAggregationKeyProcessor) SetType(v EventPipelineAggregationKeyProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineAggregationKeyProcessor) MarshalJSON() ([]byte, error) {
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
	if o.OverwriteExisting != nil {
		toSerialize["overwrite_existing"] = o.OverwriteExisting
	}
	toSerialize["sources"] = o.Sources
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineAggregationKeyProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsEnabled         *bool                                     `json:"is_enabled,omitempty"`
		Name              *string                                   `json:"name,omitempty"`
		OverwriteExisting *bool                                     `json:"overwrite_existing,omitempty"`
		Sources           *[]string                                 `json:"sources"`
		Type              *EventPipelineAggregationKeyProcessorType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Sources == nil {
		return fmt.Errorf("required field sources missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_enabled", "name", "overwrite_existing", "sources", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsEnabled = all.IsEnabled
	o.Name = all.Name
	o.OverwriteExisting = all.OverwriteExisting
	o.Sources = *all.Sources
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
