// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineStatusRemapper Use this processor if you want to assign some attributes as the official status.
//
// Each incoming status value is mapped as follows.
//
//   - Integers from 0 to 7 map to the Syslog severity standards
//
//   - Strings beginning with `emerg` or f (case-insensitive) map to `emerg` (0)
//
//   - Strings beginning with `a` (case-insensitive) map to `alert` (1)
//
//   - Strings beginning with `c` (case-insensitive) map to `critical` (2)
//
//   - Strings beginning with `err` (case-insensitive) map to `error` (3)
//
//   - Strings beginning with `w` (case-insensitive) map to `warning` (4)
//
//   - Strings beginning with `n` (case-insensitive) map to `notice` (5)
//
//   - Strings beginning with `i` (case-insensitive) map to `info` (6)
//
//   - Strings beginning with `d`, `trace` or `verbose` (case-insensitive) map to `debug` (7)
//
//   - Strings beginning with `o` or matching `OK` or `Success` (case-insensitive) map to OK
//
//   - All others map to `info` (6)
//
//     **Note:** If multiple status remapper processors can be applied to a given event,
//     only the first one (according to the pipelines order) is taken into account.
type EventPipelineStatusRemapper struct {
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// Array of source attributes.
	Sources []string `json:"sources"`
	// Type of status remapper.
	Type EventPipelineStatusRemapperType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineStatusRemapper instantiates a new EventPipelineStatusRemapper object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineStatusRemapper(sources []string, typeVar EventPipelineStatusRemapperType) *EventPipelineStatusRemapper {
	this := EventPipelineStatusRemapper{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	this.Sources = sources
	this.Type = typeVar
	return &this
}

// NewEventPipelineStatusRemapperWithDefaults instantiates a new EventPipelineStatusRemapper object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineStatusRemapperWithDefaults() *EventPipelineStatusRemapper {
	this := EventPipelineStatusRemapper{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var typeVar EventPipelineStatusRemapperType = EVENTPIPELINESTATUSREMAPPERTYPE_STATUS_REMAPPER
	this.Type = typeVar
	return &this
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineStatusRemapper) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineStatusRemapper) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineStatusRemapper) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineStatusRemapper) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineStatusRemapper) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineStatusRemapper) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineStatusRemapper) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineStatusRemapper) SetName(v string) {
	o.Name = &v
}

// GetSources returns the Sources field value.
func (o *EventPipelineStatusRemapper) GetSources() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Sources
}

// GetSourcesOk returns a tuple with the Sources field value
// and a boolean to check if the value has been set.
func (o *EventPipelineStatusRemapper) GetSourcesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Sources, true
}

// SetSources sets field value.
func (o *EventPipelineStatusRemapper) SetSources(v []string) {
	o.Sources = v
}

// GetType returns the Type field value.
func (o *EventPipelineStatusRemapper) GetType() EventPipelineStatusRemapperType {
	if o == nil {
		var ret EventPipelineStatusRemapperType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineStatusRemapper) GetTypeOk() (*EventPipelineStatusRemapperType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineStatusRemapper) SetType(v EventPipelineStatusRemapperType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineStatusRemapper) MarshalJSON() ([]byte, error) {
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
	toSerialize["sources"] = o.Sources
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineStatusRemapper) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsEnabled *bool                            `json:"is_enabled,omitempty"`
		Name      *string                          `json:"name,omitempty"`
		Sources   *[]string                        `json:"sources"`
		Type      *EventPipelineStatusRemapperType `json:"type"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"is_enabled", "name", "sources", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsEnabled = all.IsEnabled
	o.Name = all.Name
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
