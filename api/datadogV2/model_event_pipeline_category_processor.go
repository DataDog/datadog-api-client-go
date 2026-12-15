// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineCategoryProcessor Use the category processor to add a new attribute (without spaces or special characters
// in the new attribute name) to an event matching a provided search query.
// Use categories to create groups for an analytical view.
//
// **Notes**:
//
//   - The query can be done on any event attribute or tag, whether it is a facet or not.
//     Wildcards can also be used inside your query.
//   - Once the event has matched one of the processor queries, it stops.
//     Make sure they are properly ordered in case an event could match several queries.
//   - The names of the categories must be unique.
type EventPipelineCategoryProcessor struct {
	// Array of categories, each with a filter and the `name` value to assign to events that match it.
	Categories []EventPipelineCategoryProcessorCategory `json:"categories"`
	// Whether or not the processor is enabled.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// Name of the processor.
	Name *string `json:"name,omitempty"`
	// Name of the target attribute whose value is defined by the matching category.
	Target string `json:"target"`
	// Type of category processor.
	Type EventPipelineCategoryProcessorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineCategoryProcessor instantiates a new EventPipelineCategoryProcessor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineCategoryProcessor(categories []EventPipelineCategoryProcessorCategory, target string, typeVar EventPipelineCategoryProcessorType) *EventPipelineCategoryProcessor {
	this := EventPipelineCategoryProcessor{}
	this.Categories = categories
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	this.Target = target
	this.Type = typeVar
	return &this
}

// NewEventPipelineCategoryProcessorWithDefaults instantiates a new EventPipelineCategoryProcessor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineCategoryProcessorWithDefaults() *EventPipelineCategoryProcessor {
	this := EventPipelineCategoryProcessor{}
	var isEnabled bool = false
	this.IsEnabled = &isEnabled
	var typeVar EventPipelineCategoryProcessorType = EVENTPIPELINECATEGORYPROCESSORTYPE_CATEGORY_PROCESSOR
	this.Type = typeVar
	return &this
}

// GetCategories returns the Categories field value.
func (o *EventPipelineCategoryProcessor) GetCategories() []EventPipelineCategoryProcessorCategory {
	if o == nil {
		var ret []EventPipelineCategoryProcessorCategory
		return ret
	}
	return o.Categories
}

// GetCategoriesOk returns a tuple with the Categories field value
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessor) GetCategoriesOk() (*[]EventPipelineCategoryProcessorCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Categories, true
}

// SetCategories sets field value.
func (o *EventPipelineCategoryProcessor) SetCategories(v []EventPipelineCategoryProcessorCategory) {
	o.Categories = v
}

// GetIsEnabled returns the IsEnabled field value if set, zero value otherwise.
func (o *EventPipelineCategoryProcessor) GetIsEnabled() bool {
	if o == nil || o.IsEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessor) GetIsEnabledOk() (*bool, bool) {
	if o == nil || o.IsEnabled == nil {
		return nil, false
	}
	return o.IsEnabled, true
}

// HasIsEnabled returns a boolean if a field has been set.
func (o *EventPipelineCategoryProcessor) HasIsEnabled() bool {
	return o != nil && o.IsEnabled != nil
}

// SetIsEnabled gets a reference to the given bool and assigns it to the IsEnabled field.
func (o *EventPipelineCategoryProcessor) SetIsEnabled(v bool) {
	o.IsEnabled = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineCategoryProcessor) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessor) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineCategoryProcessor) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineCategoryProcessor) SetName(v string) {
	o.Name = &v
}

// GetTarget returns the Target field value.
func (o *EventPipelineCategoryProcessor) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessor) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *EventPipelineCategoryProcessor) SetTarget(v string) {
	o.Target = v
}

// GetType returns the Type field value.
func (o *EventPipelineCategoryProcessor) GetType() EventPipelineCategoryProcessorType {
	if o == nil {
		var ret EventPipelineCategoryProcessorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessor) GetTypeOk() (*EventPipelineCategoryProcessorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EventPipelineCategoryProcessor) SetType(v EventPipelineCategoryProcessorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineCategoryProcessor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["categories"] = o.Categories
	if o.IsEnabled != nil {
		toSerialize["is_enabled"] = o.IsEnabled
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
func (o *EventPipelineCategoryProcessor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Categories *[]EventPipelineCategoryProcessorCategory `json:"categories"`
		IsEnabled  *bool                                     `json:"is_enabled,omitempty"`
		Name       *string                                   `json:"name,omitempty"`
		Target     *string                                   `json:"target"`
		Type       *EventPipelineCategoryProcessorType       `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Categories == nil {
		return fmt.Errorf("required field categories missing")
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"categories", "is_enabled", "name", "target", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Categories = *all.Categories
	o.IsEnabled = all.IsEnabled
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
