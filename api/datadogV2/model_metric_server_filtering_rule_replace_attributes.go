// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringRuleReplaceAttributes Server filtering rule replace attributes. The name is kept when omitted.
type MetricServerFilteringRuleReplaceAttributes struct {
	// Entries replacing the whole entry set.
	Entries []MetricServerFilteringEntryInput `json:"entries"`
	// Name of the filtering rule.
	Name *string `json:"name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricServerFilteringRuleReplaceAttributes instantiates a new MetricServerFilteringRuleReplaceAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricServerFilteringRuleReplaceAttributes(entries []MetricServerFilteringEntryInput) *MetricServerFilteringRuleReplaceAttributes {
	this := MetricServerFilteringRuleReplaceAttributes{}
	this.Entries = entries
	return &this
}

// NewMetricServerFilteringRuleReplaceAttributesWithDefaults instantiates a new MetricServerFilteringRuleReplaceAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricServerFilteringRuleReplaceAttributesWithDefaults() *MetricServerFilteringRuleReplaceAttributes {
	this := MetricServerFilteringRuleReplaceAttributes{}
	return &this
}

// GetEntries returns the Entries field value.
func (o *MetricServerFilteringRuleReplaceAttributes) GetEntries() []MetricServerFilteringEntryInput {
	if o == nil {
		var ret []MetricServerFilteringEntryInput
		return ret
	}
	return o.Entries
}

// GetEntriesOk returns a tuple with the Entries field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleReplaceAttributes) GetEntriesOk() (*[]MetricServerFilteringEntryInput, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entries, true
}

// SetEntries sets field value.
func (o *MetricServerFilteringRuleReplaceAttributes) SetEntries(v []MetricServerFilteringEntryInput) {
	o.Entries = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *MetricServerFilteringRuleReplaceAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleReplaceAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *MetricServerFilteringRuleReplaceAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *MetricServerFilteringRuleReplaceAttributes) SetName(v string) {
	o.Name = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricServerFilteringRuleReplaceAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["entries"] = o.Entries
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricServerFilteringRuleReplaceAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entries *[]MetricServerFilteringEntryInput `json:"entries"`
		Name    *string                            `json:"name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Entries == nil {
		return fmt.Errorf("required field entries missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entries", "name"})
	} else {
		return err
	}
	o.Entries = *all.Entries
	o.Name = all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
