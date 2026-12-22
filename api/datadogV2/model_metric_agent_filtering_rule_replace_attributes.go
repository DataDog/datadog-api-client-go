// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringRuleReplaceAttributes Agent filtering rule replace attributes. The name is kept when omitted.
type MetricAgentFilteringRuleReplaceAttributes struct {
	// Entries replacing the whole entry set.
	Entries []MetricAgentFilteringEntryInput `json:"entries"`
	// Name of the filtering rule.
	Name *string `json:"name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricAgentFilteringRuleReplaceAttributes instantiates a new MetricAgentFilteringRuleReplaceAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricAgentFilteringRuleReplaceAttributes(entries []MetricAgentFilteringEntryInput) *MetricAgentFilteringRuleReplaceAttributes {
	this := MetricAgentFilteringRuleReplaceAttributes{}
	this.Entries = entries
	return &this
}

// NewMetricAgentFilteringRuleReplaceAttributesWithDefaults instantiates a new MetricAgentFilteringRuleReplaceAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricAgentFilteringRuleReplaceAttributesWithDefaults() *MetricAgentFilteringRuleReplaceAttributes {
	this := MetricAgentFilteringRuleReplaceAttributes{}
	return &this
}

// GetEntries returns the Entries field value.
func (o *MetricAgentFilteringRuleReplaceAttributes) GetEntries() []MetricAgentFilteringEntryInput {
	if o == nil {
		var ret []MetricAgentFilteringEntryInput
		return ret
	}
	return o.Entries
}

// GetEntriesOk returns a tuple with the Entries field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleReplaceAttributes) GetEntriesOk() (*[]MetricAgentFilteringEntryInput, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entries, true
}

// SetEntries sets field value.
func (o *MetricAgentFilteringRuleReplaceAttributes) SetEntries(v []MetricAgentFilteringEntryInput) {
	o.Entries = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *MetricAgentFilteringRuleReplaceAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleReplaceAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *MetricAgentFilteringRuleReplaceAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *MetricAgentFilteringRuleReplaceAttributes) SetName(v string) {
	o.Name = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricAgentFilteringRuleReplaceAttributes) MarshalJSON() ([]byte, error) {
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
func (o *MetricAgentFilteringRuleReplaceAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entries *[]MetricAgentFilteringEntryInput `json:"entries"`
		Name    *string                           `json:"name,omitempty"`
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
