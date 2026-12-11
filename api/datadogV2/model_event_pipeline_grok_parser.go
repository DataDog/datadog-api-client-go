// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineGrokParser Create custom grok rules to parse the full message or a specific attribute of your raw event.
type EventPipelineGrokParser struct {
	// Set of rules for the grok parser.
	Grok EventPipelineGrokParserRules `json:"grok"`
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// List of sample events to test this grok parser.
	Samples []string `json:"samples,omitempty"`
	// Name of the event attribute to parse.
	Source string `json:"source"`
	// Type of grok parser.
	Type EventPipelineGrokParserType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineGrokParser instantiates a new EventPipelineGrokParser object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineGrokParser(grok EventPipelineGrokParserRules, source string, typeVar EventPipelineGrokParserType) *EventPipelineGrokParser {
	this := EventPipelineGrokParser{}
	this.Grok = grok
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	this.Source = source
	this.Type = typeVar
	return &this
}

// NewEventPipelineGrokParserWithDefaults instantiates a new EventPipelineGrokParser object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineGrokParserWithDefaults() *EventPipelineGrokParser {
	this := EventPipelineGrokParser{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var source string = "message"
	this.Source = source
	var typeVar EventPipelineGrokParserType = EVENTPIPELINEGROKPARSERTYPE_GROK_PARSER
	this.Type = typeVar
	return &this
}

// GetGrok returns the Grok field value.
func (o *EventPipelineGrokParser) GetGrok() EventPipelineGrokParserRules {
	if o == nil {
		var ret EventPipelineGrokParserRules
		return ret
	}
	return o.Grok
}

// GetGrokOk returns a tuple with the Grok field value
// and a boolean to check if the value has been set.
func (o *EventPipelineGrokParser) GetGrokOk() (*EventPipelineGrokParserRules, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Grok, true
}

// SetGrok sets field value.
func (o *EventPipelineGrokParser) SetGrok(v EventPipelineGrokParserRules) {
	o.Grok = v
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineGrokParser) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineGrokParser) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineGrokParser) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineGrokParser) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineGrokParser) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineGrokParser) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineGrokParser) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineGrokParser) SetName(v string) {
	o.Name = &v
}

// GetSamples returns the Samples field value if set, zero value otherwise.
func (o *EventPipelineGrokParser) GetSamples() []string {
	if o == nil || o.Samples == nil {
		var ret []string
		return ret
	}
	return o.Samples
}

// GetSamplesOk returns a tuple with the Samples field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineGrokParser) GetSamplesOk() (*[]string, bool) {
	if o == nil || o.Samples == nil {
		return nil, false
	}
	return &o.Samples, true
}

// HasSamples returns a boolean if a field has been set.
func (o *EventPipelineGrokParser) HasSamples() bool {
	return o != nil && o.Samples != nil
}

// SetSamples gets a reference to the given []string and assigns it to the Samples field.
func (o *EventPipelineGrokParser) SetSamples(v []string) {
	o.Samples = v
}

// GetSource returns the Source field value.
func (o *EventPipelineGrokParser) GetSource() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *EventPipelineGrokParser) GetSourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *EventPipelineGrokParser) SetSource(v string) {
	o.Source = v
}

// GetType returns the Type field value.
func (o *EventPipelineGrokParser) GetType() EventPipelineGrokParserType {
	if o == nil {
		var ret EventPipelineGrokParserType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineGrokParser) GetTypeOk() (*EventPipelineGrokParserType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineGrokParser) SetType(v EventPipelineGrokParserType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineGrokParser) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["grok"] = o.Grok
	if o.IsEnabled != nil {
		toSerialize["is_enabled"] = o.IsEnabled
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Samples != nil {
		toSerialize["samples"] = o.Samples
	}
	toSerialize["source"] = o.Source
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineGrokParser) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Grok      *EventPipelineGrokParserRules `json:"grok"`
		IsEnabled *bool                         `json:"is_enabled,omitempty"`
		Name      *string                       `json:"name,omitempty"`
		Samples   []string                      `json:"samples,omitempty"`
		Source    *string                       `json:"source"`
		Type      *EventPipelineGrokParserType  `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Grok == nil {
		return fmt.Errorf("required field grok missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"grok", "is_enabled", "name", "samples", "source", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Grok.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Grok = *all.Grok
	o.IsEnabled = all.IsEnabled
	o.Name = all.Name
	o.Samples = all.Samples
	o.Source = *all.Source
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
