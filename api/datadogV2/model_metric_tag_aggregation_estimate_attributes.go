// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationEstimateAttributes Attributes of a tag aggregation estimate. Cardinalities are Ingested timeseries, without the distribution multiplier.
type MetricTagAggregationEstimateAttributes struct {
	// Ingested cardinality over the last hour. Null unless `status` is `ok`.
	CurrentIngestedCardinality datadog.NullableInt64 `json:"current_ingested_cardinality"`
	// End of the window the estimate is based on. Only set when `status` is `ok`.
	EstimatedAt *time.Time `json:"estimated_at,omitempty"`
	// Estimated Ingested cardinality once the Agent aggregates the metric. Null unless `status` is `ok`.
	EstimatedIngestedCardinality datadog.NullableInt64 `json:"estimated_ingested_cardinality"`
	// Estimated reduction: 1 minus estimated over current Ingested cardinality, between 0 and 1. Null unless `status` is `ok`.
	EstimatedReductionRatio datadog.NullableFloat64 `json:"estimated_reduction_ratio"`
	// Whether `tags` is an exclude list instead of an include list.
	ExcludeTagsMode bool `json:"exclude_tags_mode"`
	// Metric type.
	MetricType *string `json:"metric_type,omitempty"`
	// Why an estimate was or wasn't computed. Only `ok` carries cardinalities.
	// - `unsupported_metric_type`: Agent-side tag aggregation only applies to distributions and rates.
	// - `no_tag_configuration`: the metric has no tag configuration, or an empty exclude list, so there is nothing to aggregate away.
	// - `recently_configured`: the tag configuration changed inside the estimation window.
	// - `no_ingested_volume`: the metric reported no Ingested cardinality over the last hour.
	// - `no_cardinality_data`: the estimator had no data for the metric over the estimation window.
	// - `metric_not_found`: the metric doesn't exist.
	// - `error`: the estimate failed or didn't finish in time; retrying may succeed.
	Status MetricTagAggregationEstimateStatus `json:"status"`
	// Tags of the metric's tag configuration that the Agent aggregates down to. The Agent always keeps `host`.
	Tags []string `json:"tags"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationEstimateAttributes instantiates a new MetricTagAggregationEstimateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationEstimateAttributes(currentIngestedCardinality datadog.NullableInt64, estimatedIngestedCardinality datadog.NullableInt64, estimatedReductionRatio datadog.NullableFloat64, excludeTagsMode bool, status MetricTagAggregationEstimateStatus, tags []string) *MetricTagAggregationEstimateAttributes {
	this := MetricTagAggregationEstimateAttributes{}
	this.CurrentIngestedCardinality = currentIngestedCardinality
	this.EstimatedIngestedCardinality = estimatedIngestedCardinality
	this.EstimatedReductionRatio = estimatedReductionRatio
	this.ExcludeTagsMode = excludeTagsMode
	this.Status = status
	this.Tags = tags
	return &this
}

// NewMetricTagAggregationEstimateAttributesWithDefaults instantiates a new MetricTagAggregationEstimateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationEstimateAttributesWithDefaults() *MetricTagAggregationEstimateAttributes {
	this := MetricTagAggregationEstimateAttributes{}
	return &this
}

// GetCurrentIngestedCardinality returns the CurrentIngestedCardinality field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *MetricTagAggregationEstimateAttributes) GetCurrentIngestedCardinality() int64 {
	if o == nil || o.CurrentIngestedCardinality.Get() == nil {
		var ret int64
		return ret
	}
	return *o.CurrentIngestedCardinality.Get()
}

// GetCurrentIngestedCardinalityOk returns a tuple with the CurrentIngestedCardinality field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MetricTagAggregationEstimateAttributes) GetCurrentIngestedCardinalityOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CurrentIngestedCardinality.Get(), o.CurrentIngestedCardinality.IsSet()
}

// SetCurrentIngestedCardinality sets field value.
func (o *MetricTagAggregationEstimateAttributes) SetCurrentIngestedCardinality(v int64) {
	o.CurrentIngestedCardinality.Set(&v)
}

// GetEstimatedAt returns the EstimatedAt field value if set, zero value otherwise.
func (o *MetricTagAggregationEstimateAttributes) GetEstimatedAt() time.Time {
	if o == nil || o.EstimatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.EstimatedAt
}

// GetEstimatedAtOk returns a tuple with the EstimatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationEstimateAttributes) GetEstimatedAtOk() (*time.Time, bool) {
	if o == nil || o.EstimatedAt == nil {
		return nil, false
	}
	return o.EstimatedAt, true
}

// HasEstimatedAt returns a boolean if a field has been set.
func (o *MetricTagAggregationEstimateAttributes) HasEstimatedAt() bool {
	return o != nil && o.EstimatedAt != nil
}

// SetEstimatedAt gets a reference to the given time.Time and assigns it to the EstimatedAt field.
func (o *MetricTagAggregationEstimateAttributes) SetEstimatedAt(v time.Time) {
	o.EstimatedAt = &v
}

// GetEstimatedIngestedCardinality returns the EstimatedIngestedCardinality field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *MetricTagAggregationEstimateAttributes) GetEstimatedIngestedCardinality() int64 {
	if o == nil || o.EstimatedIngestedCardinality.Get() == nil {
		var ret int64
		return ret
	}
	return *o.EstimatedIngestedCardinality.Get()
}

// GetEstimatedIngestedCardinalityOk returns a tuple with the EstimatedIngestedCardinality field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MetricTagAggregationEstimateAttributes) GetEstimatedIngestedCardinalityOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.EstimatedIngestedCardinality.Get(), o.EstimatedIngestedCardinality.IsSet()
}

// SetEstimatedIngestedCardinality sets field value.
func (o *MetricTagAggregationEstimateAttributes) SetEstimatedIngestedCardinality(v int64) {
	o.EstimatedIngestedCardinality.Set(&v)
}

// GetEstimatedReductionRatio returns the EstimatedReductionRatio field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *MetricTagAggregationEstimateAttributes) GetEstimatedReductionRatio() float64 {
	if o == nil || o.EstimatedReductionRatio.Get() == nil {
		var ret float64
		return ret
	}
	return *o.EstimatedReductionRatio.Get()
}

// GetEstimatedReductionRatioOk returns a tuple with the EstimatedReductionRatio field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MetricTagAggregationEstimateAttributes) GetEstimatedReductionRatioOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.EstimatedReductionRatio.Get(), o.EstimatedReductionRatio.IsSet()
}

// SetEstimatedReductionRatio sets field value.
func (o *MetricTagAggregationEstimateAttributes) SetEstimatedReductionRatio(v float64) {
	o.EstimatedReductionRatio.Set(&v)
}

// GetExcludeTagsMode returns the ExcludeTagsMode field value.
func (o *MetricTagAggregationEstimateAttributes) GetExcludeTagsMode() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ExcludeTagsMode
}

// GetExcludeTagsModeOk returns a tuple with the ExcludeTagsMode field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationEstimateAttributes) GetExcludeTagsModeOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExcludeTagsMode, true
}

// SetExcludeTagsMode sets field value.
func (o *MetricTagAggregationEstimateAttributes) SetExcludeTagsMode(v bool) {
	o.ExcludeTagsMode = v
}

// GetMetricType returns the MetricType field value if set, zero value otherwise.
func (o *MetricTagAggregationEstimateAttributes) GetMetricType() string {
	if o == nil || o.MetricType == nil {
		var ret string
		return ret
	}
	return *o.MetricType
}

// GetMetricTypeOk returns a tuple with the MetricType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationEstimateAttributes) GetMetricTypeOk() (*string, bool) {
	if o == nil || o.MetricType == nil {
		return nil, false
	}
	return o.MetricType, true
}

// HasMetricType returns a boolean if a field has been set.
func (o *MetricTagAggregationEstimateAttributes) HasMetricType() bool {
	return o != nil && o.MetricType != nil
}

// SetMetricType gets a reference to the given string and assigns it to the MetricType field.
func (o *MetricTagAggregationEstimateAttributes) SetMetricType(v string) {
	o.MetricType = &v
}

// GetStatus returns the Status field value.
func (o *MetricTagAggregationEstimateAttributes) GetStatus() MetricTagAggregationEstimateStatus {
	if o == nil {
		var ret MetricTagAggregationEstimateStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationEstimateAttributes) GetStatusOk() (*MetricTagAggregationEstimateStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *MetricTagAggregationEstimateAttributes) SetStatus(v MetricTagAggregationEstimateStatus) {
	o.Status = v
}

// GetTags returns the Tags field value.
func (o *MetricTagAggregationEstimateAttributes) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationEstimateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *MetricTagAggregationEstimateAttributes) SetTags(v []string) {
	o.Tags = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationEstimateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["current_ingested_cardinality"] = o.CurrentIngestedCardinality.Get()
	if o.EstimatedAt != nil {
		if o.EstimatedAt.Nanosecond() == 0 {
			toSerialize["estimated_at"] = o.EstimatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["estimated_at"] = o.EstimatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["estimated_ingested_cardinality"] = o.EstimatedIngestedCardinality.Get()
	toSerialize["estimated_reduction_ratio"] = o.EstimatedReductionRatio.Get()
	toSerialize["exclude_tags_mode"] = o.ExcludeTagsMode
	if o.MetricType != nil {
		toSerialize["metric_type"] = o.MetricType
	}
	toSerialize["status"] = o.Status
	toSerialize["tags"] = o.Tags

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationEstimateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CurrentIngestedCardinality   datadog.NullableInt64               `json:"current_ingested_cardinality"`
		EstimatedAt                  *time.Time                          `json:"estimated_at,omitempty"`
		EstimatedIngestedCardinality datadog.NullableInt64               `json:"estimated_ingested_cardinality"`
		EstimatedReductionRatio      datadog.NullableFloat64             `json:"estimated_reduction_ratio"`
		ExcludeTagsMode              *bool                               `json:"exclude_tags_mode"`
		MetricType                   *string                             `json:"metric_type,omitempty"`
		Status                       *MetricTagAggregationEstimateStatus `json:"status"`
		Tags                         *[]string                           `json:"tags"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.CurrentIngestedCardinality.IsSet() {
		return fmt.Errorf("required field current_ingested_cardinality missing")
	}
	if !all.EstimatedIngestedCardinality.IsSet() {
		return fmt.Errorf("required field estimated_ingested_cardinality missing")
	}
	if !all.EstimatedReductionRatio.IsSet() {
		return fmt.Errorf("required field estimated_reduction_ratio missing")
	}
	if all.ExcludeTagsMode == nil {
		return fmt.Errorf("required field exclude_tags_mode missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"current_ingested_cardinality", "estimated_at", "estimated_ingested_cardinality", "estimated_reduction_ratio", "exclude_tags_mode", "metric_type", "status", "tags"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CurrentIngestedCardinality = all.CurrentIngestedCardinality
	o.EstimatedAt = all.EstimatedAt
	o.EstimatedIngestedCardinality = all.EstimatedIngestedCardinality
	o.EstimatedReductionRatio = all.EstimatedReductionRatio
	o.ExcludeTagsMode = *all.ExcludeTagsMode
	o.MetricType = all.MetricType
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = *all.Tags

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
