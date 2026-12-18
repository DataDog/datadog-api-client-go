// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringRuleMutationAttributes Result of a create, replace, or update of a filtering rule.
type MetricFilteringRuleMutationAttributes struct {
	// Number of requested entries that were filtered out and not saved.
	FilteredOutEntriesCount int64 `json:"filtered_out_entries_count"`
	// Human-readable message about the filtered out entries. Omitted when `filtered_out_entries_count` is `0`.
	FilteredOutEntriesMessage *string `json:"filtered_out_entries_message,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricFilteringRuleMutationAttributes instantiates a new MetricFilteringRuleMutationAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricFilteringRuleMutationAttributes(filteredOutEntriesCount int64) *MetricFilteringRuleMutationAttributes {
	this := MetricFilteringRuleMutationAttributes{}
	this.FilteredOutEntriesCount = filteredOutEntriesCount
	return &this
}

// NewMetricFilteringRuleMutationAttributesWithDefaults instantiates a new MetricFilteringRuleMutationAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricFilteringRuleMutationAttributesWithDefaults() *MetricFilteringRuleMutationAttributes {
	this := MetricFilteringRuleMutationAttributes{}
	return &this
}

// GetFilteredOutEntriesCount returns the FilteredOutEntriesCount field value.
func (o *MetricFilteringRuleMutationAttributes) GetFilteredOutEntriesCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FilteredOutEntriesCount
}

// GetFilteredOutEntriesCountOk returns a tuple with the FilteredOutEntriesCount field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleMutationAttributes) GetFilteredOutEntriesCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FilteredOutEntriesCount, true
}

// SetFilteredOutEntriesCount sets field value.
func (o *MetricFilteringRuleMutationAttributes) SetFilteredOutEntriesCount(v int64) {
	o.FilteredOutEntriesCount = v
}

// GetFilteredOutEntriesMessage returns the FilteredOutEntriesMessage field value if set, zero value otherwise.
func (o *MetricFilteringRuleMutationAttributes) GetFilteredOutEntriesMessage() string {
	if o == nil || o.FilteredOutEntriesMessage == nil {
		var ret string
		return ret
	}
	return *o.FilteredOutEntriesMessage
}

// GetFilteredOutEntriesMessageOk returns a tuple with the FilteredOutEntriesMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleMutationAttributes) GetFilteredOutEntriesMessageOk() (*string, bool) {
	if o == nil || o.FilteredOutEntriesMessage == nil {
		return nil, false
	}
	return o.FilteredOutEntriesMessage, true
}

// HasFilteredOutEntriesMessage returns a boolean if a field has been set.
func (o *MetricFilteringRuleMutationAttributes) HasFilteredOutEntriesMessage() bool {
	return o != nil && o.FilteredOutEntriesMessage != nil
}

// SetFilteredOutEntriesMessage gets a reference to the given string and assigns it to the FilteredOutEntriesMessage field.
func (o *MetricFilteringRuleMutationAttributes) SetFilteredOutEntriesMessage(v string) {
	o.FilteredOutEntriesMessage = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricFilteringRuleMutationAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["filtered_out_entries_count"] = o.FilteredOutEntriesCount
	if o.FilteredOutEntriesMessage != nil {
		toSerialize["filtered_out_entries_message"] = o.FilteredOutEntriesMessage
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricFilteringRuleMutationAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FilteredOutEntriesCount   *int64  `json:"filtered_out_entries_count"`
		FilteredOutEntriesMessage *string `json:"filtered_out_entries_message,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FilteredOutEntriesCount == nil {
		return fmt.Errorf("required field filtered_out_entries_count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"filtered_out_entries_count", "filtered_out_entries_message"})
	} else {
		return err
	}
	o.FilteredOutEntriesCount = *all.FilteredOutEntriesCount
	o.FilteredOutEntriesMessage = all.FilteredOutEntriesMessage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
