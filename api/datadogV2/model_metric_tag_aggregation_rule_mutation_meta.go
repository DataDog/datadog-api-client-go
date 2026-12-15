// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleMutationMeta Metrics skipped by a create or update of a tag aggregation rule. Counts and messages are omitted when no metric was skipped for that reason.
type MetricTagAggregationRuleMutationMeta struct {
	// Number of requested metrics skipped because they have no tag configuration.
	MetricsWithoutConfigCount *int64 `json:"metrics_without_config_count,omitempty"`
	// Message about the metrics skipped for having no tag configuration.
	MetricsWithoutConfigMessage *string `json:"metrics_without_config_message,omitempty"`
	// Number of requested metrics skipped because they are not distributions or rates submitted through the Datadog Agent.
	UnsupportedMetricTypeCount *int64 `json:"unsupported_metric_type_count,omitempty"`
	// Message about the metrics skipped for their type or origin.
	UnsupportedMetricTypeMessage *string `json:"unsupported_metric_type_message,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleMutationMeta instantiates a new MetricTagAggregationRuleMutationMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleMutationMeta() *MetricTagAggregationRuleMutationMeta {
	this := MetricTagAggregationRuleMutationMeta{}
	return &this
}

// NewMetricTagAggregationRuleMutationMetaWithDefaults instantiates a new MetricTagAggregationRuleMutationMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleMutationMetaWithDefaults() *MetricTagAggregationRuleMutationMeta {
	this := MetricTagAggregationRuleMutationMeta{}
	return &this
}

// GetMetricsWithoutConfigCount returns the MetricsWithoutConfigCount field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleMutationMeta) GetMetricsWithoutConfigCount() int64 {
	if o == nil || o.MetricsWithoutConfigCount == nil {
		var ret int64
		return ret
	}
	return *o.MetricsWithoutConfigCount
}

// GetMetricsWithoutConfigCountOk returns a tuple with the MetricsWithoutConfigCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMutationMeta) GetMetricsWithoutConfigCountOk() (*int64, bool) {
	if o == nil || o.MetricsWithoutConfigCount == nil {
		return nil, false
	}
	return o.MetricsWithoutConfigCount, true
}

// HasMetricsWithoutConfigCount returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleMutationMeta) HasMetricsWithoutConfigCount() bool {
	return o != nil && o.MetricsWithoutConfigCount != nil
}

// SetMetricsWithoutConfigCount gets a reference to the given int64 and assigns it to the MetricsWithoutConfigCount field.
func (o *MetricTagAggregationRuleMutationMeta) SetMetricsWithoutConfigCount(v int64) {
	o.MetricsWithoutConfigCount = &v
}

// GetMetricsWithoutConfigMessage returns the MetricsWithoutConfigMessage field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleMutationMeta) GetMetricsWithoutConfigMessage() string {
	if o == nil || o.MetricsWithoutConfigMessage == nil {
		var ret string
		return ret
	}
	return *o.MetricsWithoutConfigMessage
}

// GetMetricsWithoutConfigMessageOk returns a tuple with the MetricsWithoutConfigMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMutationMeta) GetMetricsWithoutConfigMessageOk() (*string, bool) {
	if o == nil || o.MetricsWithoutConfigMessage == nil {
		return nil, false
	}
	return o.MetricsWithoutConfigMessage, true
}

// HasMetricsWithoutConfigMessage returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleMutationMeta) HasMetricsWithoutConfigMessage() bool {
	return o != nil && o.MetricsWithoutConfigMessage != nil
}

// SetMetricsWithoutConfigMessage gets a reference to the given string and assigns it to the MetricsWithoutConfigMessage field.
func (o *MetricTagAggregationRuleMutationMeta) SetMetricsWithoutConfigMessage(v string) {
	o.MetricsWithoutConfigMessage = &v
}

// GetUnsupportedMetricTypeCount returns the UnsupportedMetricTypeCount field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleMutationMeta) GetUnsupportedMetricTypeCount() int64 {
	if o == nil || o.UnsupportedMetricTypeCount == nil {
		var ret int64
		return ret
	}
	return *o.UnsupportedMetricTypeCount
}

// GetUnsupportedMetricTypeCountOk returns a tuple with the UnsupportedMetricTypeCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMutationMeta) GetUnsupportedMetricTypeCountOk() (*int64, bool) {
	if o == nil || o.UnsupportedMetricTypeCount == nil {
		return nil, false
	}
	return o.UnsupportedMetricTypeCount, true
}

// HasUnsupportedMetricTypeCount returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleMutationMeta) HasUnsupportedMetricTypeCount() bool {
	return o != nil && o.UnsupportedMetricTypeCount != nil
}

// SetUnsupportedMetricTypeCount gets a reference to the given int64 and assigns it to the UnsupportedMetricTypeCount field.
func (o *MetricTagAggregationRuleMutationMeta) SetUnsupportedMetricTypeCount(v int64) {
	o.UnsupportedMetricTypeCount = &v
}

// GetUnsupportedMetricTypeMessage returns the UnsupportedMetricTypeMessage field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleMutationMeta) GetUnsupportedMetricTypeMessage() string {
	if o == nil || o.UnsupportedMetricTypeMessage == nil {
		var ret string
		return ret
	}
	return *o.UnsupportedMetricTypeMessage
}

// GetUnsupportedMetricTypeMessageOk returns a tuple with the UnsupportedMetricTypeMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMutationMeta) GetUnsupportedMetricTypeMessageOk() (*string, bool) {
	if o == nil || o.UnsupportedMetricTypeMessage == nil {
		return nil, false
	}
	return o.UnsupportedMetricTypeMessage, true
}

// HasUnsupportedMetricTypeMessage returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleMutationMeta) HasUnsupportedMetricTypeMessage() bool {
	return o != nil && o.UnsupportedMetricTypeMessage != nil
}

// SetUnsupportedMetricTypeMessage gets a reference to the given string and assigns it to the UnsupportedMetricTypeMessage field.
func (o *MetricTagAggregationRuleMutationMeta) SetUnsupportedMetricTypeMessage(v string) {
	o.UnsupportedMetricTypeMessage = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleMutationMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.MetricsWithoutConfigCount != nil {
		toSerialize["metrics_without_config_count"] = o.MetricsWithoutConfigCount
	}
	if o.MetricsWithoutConfigMessage != nil {
		toSerialize["metrics_without_config_message"] = o.MetricsWithoutConfigMessage
	}
	if o.UnsupportedMetricTypeCount != nil {
		toSerialize["unsupported_metric_type_count"] = o.UnsupportedMetricTypeCount
	}
	if o.UnsupportedMetricTypeMessage != nil {
		toSerialize["unsupported_metric_type_message"] = o.UnsupportedMetricTypeMessage
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleMutationMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		MetricsWithoutConfigCount    *int64  `json:"metrics_without_config_count,omitempty"`
		MetricsWithoutConfigMessage  *string `json:"metrics_without_config_message,omitempty"`
		UnsupportedMetricTypeCount   *int64  `json:"unsupported_metric_type_count,omitempty"`
		UnsupportedMetricTypeMessage *string `json:"unsupported_metric_type_message,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"metrics_without_config_count", "metrics_without_config_message", "unsupported_metric_type_count", "unsupported_metric_type_message"})
	} else {
		return err
	}
	o.MetricsWithoutConfigCount = all.MetricsWithoutConfigCount
	o.MetricsWithoutConfigMessage = all.MetricsWithoutConfigMessage
	o.UnsupportedMetricTypeCount = all.UnsupportedMetricTypeCount
	o.UnsupportedMetricTypeMessage = all.UnsupportedMetricTypeMessage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
