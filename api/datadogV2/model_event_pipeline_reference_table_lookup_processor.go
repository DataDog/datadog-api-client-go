// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineReferenceTableLookupProcessor Use the lookup processor to define a mapping between an event attribute
// and a human readable value saved in a Reference Table.
// For example, you can use the lookup processor to map an internal service ID
// into a human readable service name.
type EventPipelineReferenceTableLookupProcessor struct {
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the Reference Table for the source attribute and their associated
	// target attribute values.
	LookupEnrichmentTable string `json:"lookup_enrichment_table"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// Source attribute used to perform the lookup.
	Source string `json:"source"`
	// Name of the attribute that contains the corresponding value in the mapping list.
	Target string `json:"target"`
	// Type of lookup processor.
	Type EventPipelineLookupProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineReferenceTableLookupProcessor instantiates a new EventPipelineReferenceTableLookupProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineReferenceTableLookupProcessor(lookupEnrichmentTable string, source string, target string, typeVar EventPipelineLookupProcessorType) *EventPipelineReferenceTableLookupProcessor {
	this := EventPipelineReferenceTableLookupProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	this.LookupEnrichmentTable = lookupEnrichmentTable
	this.Source = source
	this.Target = target
	this.Type = typeVar
	return &this
}

// NewEventPipelineReferenceTableLookupProcessorWithDefaults instantiates a new EventPipelineReferenceTableLookupProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineReferenceTableLookupProcessorWithDefaults() *EventPipelineReferenceTableLookupProcessor {
	this := EventPipelineReferenceTableLookupProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var typeVar EventPipelineLookupProcessorType = EVENTPIPELINELOOKUPPROCESSORTYPE_LOOKUP_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineReferenceTableLookupProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineReferenceTableLookupProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineReferenceTableLookupProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineReferenceTableLookupProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetLookupEnrichmentTable returns the LookupEnrichmentTable field value.
func (o *EventPipelineReferenceTableLookupProcessor) GetLookupEnrichmentTable() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.LookupEnrichmentTable
}

// GetLookupEnrichmentTableOk returns a tuple with the LookupEnrichmentTable field value
// and a boolean to check if the value has been set.
func (o *EventPipelineReferenceTableLookupProcessor) GetLookupEnrichmentTableOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LookupEnrichmentTable, true
}

// SetLookupEnrichmentTable sets field value.
func (o *EventPipelineReferenceTableLookupProcessor) SetLookupEnrichmentTable(v string) {
	o.LookupEnrichmentTable = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineReferenceTableLookupProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineReferenceTableLookupProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineReferenceTableLookupProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineReferenceTableLookupProcessor) SetName(v string) {
	o.Name = &v
}

// GetSource returns the Source field value.
func (o *EventPipelineReferenceTableLookupProcessor) GetSource() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *EventPipelineReferenceTableLookupProcessor) GetSourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *EventPipelineReferenceTableLookupProcessor) SetSource(v string) {
	o.Source = v
}

// GetTarget returns the Target field value.
func (o *EventPipelineReferenceTableLookupProcessor) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *EventPipelineReferenceTableLookupProcessor) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *EventPipelineReferenceTableLookupProcessor) SetTarget(v string) {
	o.Target = v
}

// GetType returns the Type field value.
func (o *EventPipelineReferenceTableLookupProcessor) GetType() EventPipelineLookupProcessorType {
	if o == nil {
		var ret EventPipelineLookupProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineReferenceTableLookupProcessor) GetTypeOk() (*EventPipelineLookupProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineReferenceTableLookupProcessor) SetType(v EventPipelineLookupProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineReferenceTableLookupProcessor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.IsEnabled != nil {
		toSerialize["is_enabled"] = o.IsEnabled
	}
	toSerialize["lookup_enrichment_table"] = o.LookupEnrichmentTable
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
func (o *EventPipelineReferenceTableLookupProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsEnabled             *bool                             `json:"is_enabled,omitempty"`
		LookupEnrichmentTable *string                           `json:"lookup_enrichment_table"`
		Name                  *string                           `json:"name,omitempty"`
		Source                *string                           `json:"source"`
		Target                *string                           `json:"target"`
		Type                  *EventPipelineLookupProcessorType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.LookupEnrichmentTable == nil {
		return fmt.Errorf("required field lookup_enrichment_table missing")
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
		datadog.DeleteKeys(additionalProperties, &[]string{"is_enabled", "lookup_enrichment_table", "name", "source", "target", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsEnabled = all.IsEnabled
	o.LookupEnrichmentTable = *all.LookupEnrichmentTable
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
