// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryOptions Options that control how the patterns are computed.
type LogsPatternsQueryOptions struct {
	// Whether logs with an empty or missing `pattern_field` are left out of the patterns.
	IgnoreEmptyValues *bool `json:"ignore_empty_values,omitempty"`
	// Maximum number of matching logs sampled to compute the patterns. When more logs
	// match the query, the patterns are computed on a sample of them.
	SampleSize *int32 `json:"sample_size,omitempty"`
	// Maximum number of sample logs returned for each pattern.
	SamplesPerPattern *int32 `json:"samples_per_pattern,omitempty"`
	// Whether pattern counts are also extrapolated from the sample to all matching logs.
	// When `false`, the counts cover only the sampled logs.
	Scaled *bool `json:"scaled,omitempty"`
	// Number of time buckets in the volume timeseries of each pattern. The buckets split
	// the time range of the query into intervals of equal length, returned in
	// `data.attributes.time_range`.
	TimeBuckets *int32 `json:"time_buckets,omitempty"`
	// Timezone used to resolve date math in `filter.from` and `filter.to`. It can be
	// GMT, UTC, an offset from UTC (such as UTC+1), or a Timezone Database identifier
	// (such as America/New_York).
	Timezone *string `json:"timezone,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternsQueryOptions instantiates a new LogsPatternsQueryOptions object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternsQueryOptions() *LogsPatternsQueryOptions {
	this := LogsPatternsQueryOptions{}
	var ignoreEmptyValues bool = false
	this.IgnoreEmptyValues = &ignoreEmptyValues
	var sampleSize int32 = 10000
	this.SampleSize = &sampleSize
	var samplesPerPattern int32 = 10
	this.SamplesPerPattern = &samplesPerPattern
	var scaled bool = true
	this.Scaled = &scaled
	var timeBuckets int32 = 10
	this.TimeBuckets = &timeBuckets
	var timezone string = "UTC"
	this.Timezone = &timezone
	return &this
}

// NewLogsPatternsQueryOptionsWithDefaults instantiates a new LogsPatternsQueryOptions object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternsQueryOptionsWithDefaults() *LogsPatternsQueryOptions {
	this := LogsPatternsQueryOptions{}
	var ignoreEmptyValues bool = false
	this.IgnoreEmptyValues = &ignoreEmptyValues
	var sampleSize int32 = 10000
	this.SampleSize = &sampleSize
	var samplesPerPattern int32 = 10
	this.SamplesPerPattern = &samplesPerPattern
	var scaled bool = true
	this.Scaled = &scaled
	var timeBuckets int32 = 10
	this.TimeBuckets = &timeBuckets
	var timezone string = "UTC"
	this.Timezone = &timezone
	return &this
}

// GetIgnoreEmptyValues returns the IgnoreEmptyValues field value if set, zero value otherwise.
func (o *LogsPatternsQueryOptions) GetIgnoreEmptyValues() bool {
	if o == nil || o.IgnoreEmptyValues == nil {
		var ret bool
		return ret
	}
	return *o.IgnoreEmptyValues
}

// GetIgnoreEmptyValuesOk returns a tuple with the IgnoreEmptyValues field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryOptions) GetIgnoreEmptyValuesOk() (*bool, bool) {
	if o == nil || o.IgnoreEmptyValues == nil {
		return nil, false
	}
	return o.IgnoreEmptyValues, true
}

// HasIgnoreEmptyValues returns a boolean if a field has been set.
func (o *LogsPatternsQueryOptions) HasIgnoreEmptyValues() bool {
	return o != nil && o.IgnoreEmptyValues != nil
}

// SetIgnoreEmptyValues gets a reference to the given bool and assigns it to the IgnoreEmptyValues field.
func (o *LogsPatternsQueryOptions) SetIgnoreEmptyValues(v bool) {
	o.IgnoreEmptyValues = &v
}

// GetSampleSize returns the SampleSize field value if set, zero value otherwise.
func (o *LogsPatternsQueryOptions) GetSampleSize() int32 {
	if o == nil || o.SampleSize == nil {
		var ret int32
		return ret
	}
	return *o.SampleSize
}

// GetSampleSizeOk returns a tuple with the SampleSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryOptions) GetSampleSizeOk() (*int32, bool) {
	if o == nil || o.SampleSize == nil {
		return nil, false
	}
	return o.SampleSize, true
}

// HasSampleSize returns a boolean if a field has been set.
func (o *LogsPatternsQueryOptions) HasSampleSize() bool {
	return o != nil && o.SampleSize != nil
}

// SetSampleSize gets a reference to the given int32 and assigns it to the SampleSize field.
func (o *LogsPatternsQueryOptions) SetSampleSize(v int32) {
	o.SampleSize = &v
}

// GetSamplesPerPattern returns the SamplesPerPattern field value if set, zero value otherwise.
func (o *LogsPatternsQueryOptions) GetSamplesPerPattern() int32 {
	if o == nil || o.SamplesPerPattern == nil {
		var ret int32
		return ret
	}
	return *o.SamplesPerPattern
}

// GetSamplesPerPatternOk returns a tuple with the SamplesPerPattern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryOptions) GetSamplesPerPatternOk() (*int32, bool) {
	if o == nil || o.SamplesPerPattern == nil {
		return nil, false
	}
	return o.SamplesPerPattern, true
}

// HasSamplesPerPattern returns a boolean if a field has been set.
func (o *LogsPatternsQueryOptions) HasSamplesPerPattern() bool {
	return o != nil && o.SamplesPerPattern != nil
}

// SetSamplesPerPattern gets a reference to the given int32 and assigns it to the SamplesPerPattern field.
func (o *LogsPatternsQueryOptions) SetSamplesPerPattern(v int32) {
	o.SamplesPerPattern = &v
}

// GetScaled returns the Scaled field value if set, zero value otherwise.
func (o *LogsPatternsQueryOptions) GetScaled() bool {
	if o == nil || o.Scaled == nil {
		var ret bool
		return ret
	}
	return *o.Scaled
}

// GetScaledOk returns a tuple with the Scaled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryOptions) GetScaledOk() (*bool, bool) {
	if o == nil || o.Scaled == nil {
		return nil, false
	}
	return o.Scaled, true
}

// HasScaled returns a boolean if a field has been set.
func (o *LogsPatternsQueryOptions) HasScaled() bool {
	return o != nil && o.Scaled != nil
}

// SetScaled gets a reference to the given bool and assigns it to the Scaled field.
func (o *LogsPatternsQueryOptions) SetScaled(v bool) {
	o.Scaled = &v
}

// GetTimeBuckets returns the TimeBuckets field value if set, zero value otherwise.
func (o *LogsPatternsQueryOptions) GetTimeBuckets() int32 {
	if o == nil || o.TimeBuckets == nil {
		var ret int32
		return ret
	}
	return *o.TimeBuckets
}

// GetTimeBucketsOk returns a tuple with the TimeBuckets field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryOptions) GetTimeBucketsOk() (*int32, bool) {
	if o == nil || o.TimeBuckets == nil {
		return nil, false
	}
	return o.TimeBuckets, true
}

// HasTimeBuckets returns a boolean if a field has been set.
func (o *LogsPatternsQueryOptions) HasTimeBuckets() bool {
	return o != nil && o.TimeBuckets != nil
}

// SetTimeBuckets gets a reference to the given int32 and assigns it to the TimeBuckets field.
func (o *LogsPatternsQueryOptions) SetTimeBuckets(v int32) {
	o.TimeBuckets = &v
}

// GetTimezone returns the Timezone field value if set, zero value otherwise.
func (o *LogsPatternsQueryOptions) GetTimezone() string {
	if o == nil || o.Timezone == nil {
		var ret string
		return ret
	}
	return *o.Timezone
}

// GetTimezoneOk returns a tuple with the Timezone field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryOptions) GetTimezoneOk() (*string, bool) {
	if o == nil || o.Timezone == nil {
		return nil, false
	}
	return o.Timezone, true
}

// HasTimezone returns a boolean if a field has been set.
func (o *LogsPatternsQueryOptions) HasTimezone() bool {
	return o != nil && o.Timezone != nil
}

// SetTimezone gets a reference to the given string and assigns it to the Timezone field.
func (o *LogsPatternsQueryOptions) SetTimezone(v string) {
	o.Timezone = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternsQueryOptions) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.IgnoreEmptyValues != nil {
		toSerialize["ignore_empty_values"] = o.IgnoreEmptyValues
	}
	if o.SampleSize != nil {
		toSerialize["sample_size"] = o.SampleSize
	}
	if o.SamplesPerPattern != nil {
		toSerialize["samples_per_pattern"] = o.SamplesPerPattern
	}
	if o.Scaled != nil {
		toSerialize["scaled"] = o.Scaled
	}
	if o.TimeBuckets != nil {
		toSerialize["time_buckets"] = o.TimeBuckets
	}
	if o.Timezone != nil {
		toSerialize["timezone"] = o.Timezone
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternsQueryOptions) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IgnoreEmptyValues *bool   `json:"ignore_empty_values,omitempty"`
		SampleSize        *int32  `json:"sample_size,omitempty"`
		SamplesPerPattern *int32  `json:"samples_per_pattern,omitempty"`
		Scaled            *bool   `json:"scaled,omitempty"`
		TimeBuckets       *int32  `json:"time_buckets,omitempty"`
		Timezone          *string `json:"timezone,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"ignore_empty_values", "sample_size", "samples_per_pattern", "scaled", "time_buckets", "timezone"})
	} else {
		return err
	}
	o.IgnoreEmptyValues = all.IgnoreEmptyValues
	o.SampleSize = all.SampleSize
	o.SamplesPerPattern = all.SamplesPerPattern
	o.Scaled = all.Scaled
	o.TimeBuckets = all.TimeBuckets
	o.Timezone = all.Timezone

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
