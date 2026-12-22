// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringRuleUpdateAttributes Server filtering rule update attributes.
type MetricServerFilteringRuleUpdateAttributes struct {
	// Entries to add.
	EntriesToAdd []MetricServerFilteringEntryInput `json:"entries_to_add,omitempty"`
	// Entries to remove.
	EntriesToRemove []MetricServerFilteringEntryInput `json:"entries_to_remove,omitempty"`
	// Name of the filtering rule.
	Name *string `json:"name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricServerFilteringRuleUpdateAttributes instantiates a new MetricServerFilteringRuleUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricServerFilteringRuleUpdateAttributes() *MetricServerFilteringRuleUpdateAttributes {
	this := MetricServerFilteringRuleUpdateAttributes{}
	return &this
}

// NewMetricServerFilteringRuleUpdateAttributesWithDefaults instantiates a new MetricServerFilteringRuleUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricServerFilteringRuleUpdateAttributesWithDefaults() *MetricServerFilteringRuleUpdateAttributes {
	this := MetricServerFilteringRuleUpdateAttributes{}
	return &this
}

// GetEntriesToAdd returns the EntriesToAdd field value if set, zero value otherwise.
func (o *MetricServerFilteringRuleUpdateAttributes) GetEntriesToAdd() []MetricServerFilteringEntryInput {
	if o == nil || o.EntriesToAdd == nil {
		var ret []MetricServerFilteringEntryInput
		return ret
	}
	return o.EntriesToAdd
}

// GetEntriesToAddOk returns a tuple with the EntriesToAdd field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleUpdateAttributes) GetEntriesToAddOk() (*[]MetricServerFilteringEntryInput, bool) {
	if o == nil || o.EntriesToAdd == nil {
		return nil, false
	}
	return &o.EntriesToAdd, true
}

// HasEntriesToAdd returns a boolean if a field has been set.
func (o *MetricServerFilteringRuleUpdateAttributes) HasEntriesToAdd() bool {
	return o != nil && o.EntriesToAdd != nil
}

// SetEntriesToAdd gets a reference to the given []MetricServerFilteringEntryInput and assigns it to the EntriesToAdd field.
func (o *MetricServerFilteringRuleUpdateAttributes) SetEntriesToAdd(v []MetricServerFilteringEntryInput) {
	o.EntriesToAdd = v
}

// GetEntriesToRemove returns the EntriesToRemove field value if set, zero value otherwise.
func (o *MetricServerFilteringRuleUpdateAttributes) GetEntriesToRemove() []MetricServerFilteringEntryInput {
	if o == nil || o.EntriesToRemove == nil {
		var ret []MetricServerFilteringEntryInput
		return ret
	}
	return o.EntriesToRemove
}

// GetEntriesToRemoveOk returns a tuple with the EntriesToRemove field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleUpdateAttributes) GetEntriesToRemoveOk() (*[]MetricServerFilteringEntryInput, bool) {
	if o == nil || o.EntriesToRemove == nil {
		return nil, false
	}
	return &o.EntriesToRemove, true
}

// HasEntriesToRemove returns a boolean if a field has been set.
func (o *MetricServerFilteringRuleUpdateAttributes) HasEntriesToRemove() bool {
	return o != nil && o.EntriesToRemove != nil
}

// SetEntriesToRemove gets a reference to the given []MetricServerFilteringEntryInput and assigns it to the EntriesToRemove field.
func (o *MetricServerFilteringRuleUpdateAttributes) SetEntriesToRemove(v []MetricServerFilteringEntryInput) {
	o.EntriesToRemove = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *MetricServerFilteringRuleUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *MetricServerFilteringRuleUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *MetricServerFilteringRuleUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricServerFilteringRuleUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.EntriesToAdd != nil {
		toSerialize["entries_to_add"] = o.EntriesToAdd
	}
	if o.EntriesToRemove != nil {
		toSerialize["entries_to_remove"] = o.EntriesToRemove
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
func (o *MetricServerFilteringRuleUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EntriesToAdd    []MetricServerFilteringEntryInput `json:"entries_to_add,omitempty"`
		EntriesToRemove []MetricServerFilteringEntryInput `json:"entries_to_remove,omitempty"`
		Name            *string                           `json:"name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entries_to_add", "entries_to_remove", "name"})
	} else {
		return err
	}
	o.EntriesToAdd = all.EntriesToAdd
	o.EntriesToRemove = all.EntriesToRemove
	o.Name = all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
