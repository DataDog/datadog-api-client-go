// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringRuleEntryAttributes Attributes of an entry of a filtering rule.
type MetricFilteringRuleEntryAttributes struct {
	// When the entry was added to the rule in Unix seconds.
	UpdatedTimestamp *int64 `json:"updated_timestamp,omitempty"`
	// Entry value. Prefix (`metric_<agent|server>_filtering_prefixes`) and except-prefix (`metric_<agent|server>_filtering_except_prefixes`) entries must be literal metric-name prefixes ending in `.` (for example, `myapp.` or `a.b.`), starting with a letter and containing only letters, digits, periods, and underscores. Wildcard `*` (including match-all `*` and glob syntax such as `myapp.*`) and partial prefixes without a trailing dot (such as `s` or `myapp`) are not allowed on writes. Exact metric name entries (`metric_<agent|server>_filtering_metric_names`, `metric_<agent|server>_filtering_except_metric_names`) remain exact metric names with no trailing dot required.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricFilteringRuleEntryAttributes instantiates a new MetricFilteringRuleEntryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricFilteringRuleEntryAttributes(value string) *MetricFilteringRuleEntryAttributes {
	this := MetricFilteringRuleEntryAttributes{}
	this.Value = value
	return &this
}

// NewMetricFilteringRuleEntryAttributesWithDefaults instantiates a new MetricFilteringRuleEntryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricFilteringRuleEntryAttributesWithDefaults() *MetricFilteringRuleEntryAttributes {
	this := MetricFilteringRuleEntryAttributes{}
	return &this
}

// GetUpdatedTimestamp returns the UpdatedTimestamp field value if set, zero value otherwise.
func (o *MetricFilteringRuleEntryAttributes) GetUpdatedTimestamp() int64 {
	if o == nil || o.UpdatedTimestamp == nil {
		var ret int64
		return ret
	}
	return *o.UpdatedTimestamp
}

// GetUpdatedTimestampOk returns a tuple with the UpdatedTimestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleEntryAttributes) GetUpdatedTimestampOk() (*int64, bool) {
	if o == nil || o.UpdatedTimestamp == nil {
		return nil, false
	}
	return o.UpdatedTimestamp, true
}

// HasUpdatedTimestamp returns a boolean if a field has been set.
func (o *MetricFilteringRuleEntryAttributes) HasUpdatedTimestamp() bool {
	return o != nil && o.UpdatedTimestamp != nil
}

// SetUpdatedTimestamp gets a reference to the given int64 and assigns it to the UpdatedTimestamp field.
func (o *MetricFilteringRuleEntryAttributes) SetUpdatedTimestamp(v int64) {
	o.UpdatedTimestamp = &v
}

// GetValue returns the Value field value.
func (o *MetricFilteringRuleEntryAttributes) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleEntryAttributes) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *MetricFilteringRuleEntryAttributes) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricFilteringRuleEntryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.UpdatedTimestamp != nil {
		toSerialize["updated_timestamp"] = o.UpdatedTimestamp
	}
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricFilteringRuleEntryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		UpdatedTimestamp *int64  `json:"updated_timestamp,omitempty"`
		Value            *string `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"updated_timestamp", "value"})
	} else {
		return err
	}
	o.UpdatedTimestamp = all.UpdatedTimestamp
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
