// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleMetricAttributes Attributes of a metric in a tag aggregation rule.
type MetricTagAggregationRuleMetricAttributes struct {
	// Whether `tags` is an exclude list instead of an include list.
	ExcludeTagsMode bool `json:"exclude_tags_mode"`
	// Tags the Agent aggregates the metric down to, copied from the metric's tag configuration when the metric was added to the rule. Empty when that tag configuration had no tags. The Agent always keeps `host`.
	Tags []string `json:"tags"`
	// When the metric was added to the rule in Unix seconds.
	UpdatedTimestamp int64 `json:"updated_timestamp"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleMetricAttributes instantiates a new MetricTagAggregationRuleMetricAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleMetricAttributes(excludeTagsMode bool, tags []string, updatedTimestamp int64) *MetricTagAggregationRuleMetricAttributes {
	this := MetricTagAggregationRuleMetricAttributes{}
	this.ExcludeTagsMode = excludeTagsMode
	this.Tags = tags
	this.UpdatedTimestamp = updatedTimestamp
	return &this
}

// NewMetricTagAggregationRuleMetricAttributesWithDefaults instantiates a new MetricTagAggregationRuleMetricAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleMetricAttributesWithDefaults() *MetricTagAggregationRuleMetricAttributes {
	this := MetricTagAggregationRuleMetricAttributes{}
	return &this
}

// GetExcludeTagsMode returns the ExcludeTagsMode field value.
func (o *MetricTagAggregationRuleMetricAttributes) GetExcludeTagsMode() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ExcludeTagsMode
}

// GetExcludeTagsModeOk returns a tuple with the ExcludeTagsMode field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMetricAttributes) GetExcludeTagsModeOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExcludeTagsMode, true
}

// SetExcludeTagsMode sets field value.
func (o *MetricTagAggregationRuleMetricAttributes) SetExcludeTagsMode(v bool) {
	o.ExcludeTagsMode = v
}

// GetTags returns the Tags field value.
func (o *MetricTagAggregationRuleMetricAttributes) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMetricAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *MetricTagAggregationRuleMetricAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetUpdatedTimestamp returns the UpdatedTimestamp field value.
func (o *MetricTagAggregationRuleMetricAttributes) GetUpdatedTimestamp() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.UpdatedTimestamp
}

// GetUpdatedTimestampOk returns a tuple with the UpdatedTimestamp field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMetricAttributes) GetUpdatedTimestampOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedTimestamp, true
}

// SetUpdatedTimestamp sets field value.
func (o *MetricTagAggregationRuleMetricAttributes) SetUpdatedTimestamp(v int64) {
	o.UpdatedTimestamp = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleMetricAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["exclude_tags_mode"] = o.ExcludeTagsMode
	toSerialize["tags"] = o.Tags
	toSerialize["updated_timestamp"] = o.UpdatedTimestamp

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleMetricAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ExcludeTagsMode  *bool     `json:"exclude_tags_mode"`
		Tags             *[]string `json:"tags"`
		UpdatedTimestamp *int64    `json:"updated_timestamp"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ExcludeTagsMode == nil {
		return fmt.Errorf("required field exclude_tags_mode missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	if all.UpdatedTimestamp == nil {
		return fmt.Errorf("required field updated_timestamp missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"exclude_tags_mode", "tags", "updated_timestamp"})
	} else {
		return err
	}
	o.ExcludeTagsMode = *all.ExcludeTagsMode
	o.Tags = *all.Tags
	o.UpdatedTimestamp = *all.UpdatedTimestamp

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
