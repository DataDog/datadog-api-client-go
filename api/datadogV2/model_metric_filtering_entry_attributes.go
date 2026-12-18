// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringEntryAttributes Attributes of a cross-rule filtering entry.
type MetricFilteringEntryAttributes struct {
	// IDs of the rules of the same kind that contain the entry. For except-prefix and except-metric-name entries, these are the rules that declare the entry, not where it applies: exemptions are global.
	AttachedPolicies []string `json:"attached_policies,omitempty"`
	// When the entry was added to the rule in Unix seconds.
	UpdatedTimestamp *int64 `json:"updated_timestamp,omitempty"`
	// Entry value. Prefix (`metric_<agent|server>_filtering_prefixes`) and except-prefix (`metric_<agent|server>_filtering_except_prefixes`) entries must be literal metric-name prefixes ending in `.` (for example, `myapp.` or `a.b.`), starting with a letter and containing only letters, digits, periods, and underscores. Wildcard `*` (including match-all `*` and glob syntax such as `myapp.*`) and partial prefixes without a trailing dot (such as `s` or `myapp`) are not allowed on writes. Exact metric name entries (`metric_<agent|server>_filtering_metric_names`, `metric_<agent|server>_filtering_except_metric_names`) remain exact metric names with no trailing dot required.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricFilteringEntryAttributes instantiates a new MetricFilteringEntryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricFilteringEntryAttributes(value string) *MetricFilteringEntryAttributes {
	this := MetricFilteringEntryAttributes{}
	this.Value = value
	return &this
}

// NewMetricFilteringEntryAttributesWithDefaults instantiates a new MetricFilteringEntryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricFilteringEntryAttributesWithDefaults() *MetricFilteringEntryAttributes {
	this := MetricFilteringEntryAttributes{}
	return &this
}

// GetAttachedPolicies returns the AttachedPolicies field value if set, zero value otherwise.
func (o *MetricFilteringEntryAttributes) GetAttachedPolicies() []string {
	if o == nil || o.AttachedPolicies == nil {
		var ret []string
		return ret
	}
	return o.AttachedPolicies
}

// GetAttachedPoliciesOk returns a tuple with the AttachedPolicies field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricFilteringEntryAttributes) GetAttachedPoliciesOk() (*[]string, bool) {
	if o == nil || o.AttachedPolicies == nil {
		return nil, false
	}
	return &o.AttachedPolicies, true
}

// HasAttachedPolicies returns a boolean if a field has been set.
func (o *MetricFilteringEntryAttributes) HasAttachedPolicies() bool {
	return o != nil && o.AttachedPolicies != nil
}

// SetAttachedPolicies gets a reference to the given []string and assigns it to the AttachedPolicies field.
func (o *MetricFilteringEntryAttributes) SetAttachedPolicies(v []string) {
	o.AttachedPolicies = v
}

// GetUpdatedTimestamp returns the UpdatedTimestamp field value if set, zero value otherwise.
func (o *MetricFilteringEntryAttributes) GetUpdatedTimestamp() int64 {
	if o == nil || o.UpdatedTimestamp == nil {
		var ret int64
		return ret
	}
	return *o.UpdatedTimestamp
}

// GetUpdatedTimestampOk returns a tuple with the UpdatedTimestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricFilteringEntryAttributes) GetUpdatedTimestampOk() (*int64, bool) {
	if o == nil || o.UpdatedTimestamp == nil {
		return nil, false
	}
	return o.UpdatedTimestamp, true
}

// HasUpdatedTimestamp returns a boolean if a field has been set.
func (o *MetricFilteringEntryAttributes) HasUpdatedTimestamp() bool {
	return o != nil && o.UpdatedTimestamp != nil
}

// SetUpdatedTimestamp gets a reference to the given int64 and assigns it to the UpdatedTimestamp field.
func (o *MetricFilteringEntryAttributes) SetUpdatedTimestamp(v int64) {
	o.UpdatedTimestamp = &v
}

// GetValue returns the Value field value.
func (o *MetricFilteringEntryAttributes) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringEntryAttributes) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *MetricFilteringEntryAttributes) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricFilteringEntryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AttachedPolicies != nil {
		toSerialize["attached_policies"] = o.AttachedPolicies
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
func (o *MetricFilteringEntryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AttachedPolicies []string `json:"attached_policies,omitempty"`
		UpdatedTimestamp *int64   `json:"updated_timestamp,omitempty"`
		Value            *string  `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attached_policies", "updated_timestamp", "value"})
	} else {
		return err
	}
	o.AttachedPolicies = all.AttachedPolicies
	o.UpdatedTimestamp = all.UpdatedTimestamp
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
