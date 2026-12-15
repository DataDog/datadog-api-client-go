// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineCategoryProcessorCategory A filter and the value assigned to events that match it.
type EventPipelineCategoryProcessorCategory struct {
	// Filter that selects the events a pipeline or category applies to.
	Filter *EventPipelineFilter `json:"filter,omitempty"`
	// Value to assign to the target attribute.
	Name *string `json:"name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineCategoryProcessorCategory instantiates a new EventPipelineCategoryProcessorCategory object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineCategoryProcessorCategory() *EventPipelineCategoryProcessorCategory {
	this := EventPipelineCategoryProcessorCategory{}
	return &this
}

// NewEventPipelineCategoryProcessorCategoryWithDefaults instantiates a new EventPipelineCategoryProcessorCategory object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineCategoryProcessorCategoryWithDefaults() *EventPipelineCategoryProcessorCategory {
	this := EventPipelineCategoryProcessorCategory{}
	return &this
}

// GetFilter returns the Filter field value if set, zero value otherwise.
func (o *EventPipelineCategoryProcessorCategory) GetFilter() EventPipelineFilter {
	if o == nil || o.Filter == nil {
		var ret EventPipelineFilter
		return ret
	}
	return *o.Filter
}

// GetFilterOk returns a tuple with the Filter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessorCategory) GetFilterOk() (*EventPipelineFilter, bool) {
	if o == nil || o.Filter == nil {
		return nil, false
	}
	return o.Filter, true
}

// HasFilter returns a boolean if a field has been set.
func (o *EventPipelineCategoryProcessorCategory) HasFilter() bool {
	return o != nil && o.Filter != nil
}

// SetFilter gets a reference to the given EventPipelineFilter and assigns it to the Filter field.
func (o *EventPipelineCategoryProcessorCategory) SetFilter(v EventPipelineFilter) {
	o.Filter = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *EventPipelineCategoryProcessorCategory) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EventPipelineCategoryProcessorCategory) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *EventPipelineCategoryProcessorCategory) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *EventPipelineCategoryProcessorCategory) SetName(v string) {
	o.Name = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineCategoryProcessorCategory) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Filter != nil {
		toSerialize["filter"] = o.Filter
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineCategoryProcessorCategory) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Filter *EventPipelineFilter `json:"filter,omitempty"`
		Name   *string              `json:"name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"filter", "name"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Filter != nil && all.Filter.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Filter = all.Filter
	o.Name = all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
