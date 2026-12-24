// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPattern A pattern and the logs that match it.
type LogsPattern struct {
	// Number of logs extrapolated from the sample to all matching logs.
	EstimatedCount *LogsPatternCountEstimate `json:"estimated_count,omitempty"`
	// Estimated number of matching logs that belong to the pattern, for each time bucket.
	// Only returned when `options.scaled` is `true`.
	EstimatedCountByTimeBucket []LogsPatternCountEstimate `json:"estimated_count_by_time_bucket,omitempty"`
	// Timestamp of the oldest sampled log that matches the pattern.
	FirstSeen time.Time `json:"first_seen"`
	// Values of the `group_by` attributes shared by the logs of the pattern. Empty when
	// `group_by` is an empty array.
	Group map[string]string `json:"group"`
	// Timestamp of the most recent sampled log that matches the pattern.
	LastSeen time.Time `json:"last_seen"`
	// Text of the logs, with its variable parts replaced by wildcards (`*`).
	Pattern string `json:"pattern"`
	// Share of the matching logs that belong to the pattern, between 0 and 100.
	// Only returned when `options.scaled` is `true`.
	PercentOfLogs *float64 `json:"percent_of_logs,omitempty"`
	// Search query that matches the logs of the pattern.
	Query string `json:"query"`
	// Position of the pattern, starting at 1 for the most frequent one.
	Rank int64 `json:"rank"`
	// Number of sampled logs that match the pattern.
	SampledCount int64 `json:"sampled_count"`
	// Number of sampled logs that match the pattern, for each time bucket, from the oldest to
	// the most recent. See `data.attributes.time_range` for the bucket bounds.
	SampledCountByTimeBucket []int64 `json:"sampled_count_by_time_bucket"`
	// Sample logs that match the pattern.
	Samples []LogsPatternSample `json:"samples"`
	// Index that holds the most sampled logs of the pattern.
	TopIndex *LogsPatternTopIndex `json:"top_index,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPattern instantiates a new LogsPattern object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPattern(firstSeen time.Time, group map[string]string, lastSeen time.Time, pattern string, query string, rank int64, sampledCount int64, sampledCountByTimeBucket []int64, samples []LogsPatternSample) *LogsPattern {
	this := LogsPattern{}
	this.FirstSeen = firstSeen
	this.Group = group
	this.LastSeen = lastSeen
	this.Pattern = pattern
	this.Query = query
	this.Rank = rank
	this.SampledCount = sampledCount
	this.SampledCountByTimeBucket = sampledCountByTimeBucket
	this.Samples = samples
	return &this
}

// NewLogsPatternWithDefaults instantiates a new LogsPattern object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternWithDefaults() *LogsPattern {
	this := LogsPattern{}
	return &this
}

// GetEstimatedCount returns the EstimatedCount field value if set, zero value otherwise.
func (o *LogsPattern) GetEstimatedCount() LogsPatternCountEstimate {
	if o == nil || o.EstimatedCount == nil {
		var ret LogsPatternCountEstimate
		return ret
	}
	return *o.EstimatedCount
}

// GetEstimatedCountOk returns a tuple with the EstimatedCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetEstimatedCountOk() (*LogsPatternCountEstimate, bool) {
	if o == nil || o.EstimatedCount == nil {
		return nil, false
	}
	return o.EstimatedCount, true
}

// HasEstimatedCount returns a boolean if a field has been set.
func (o *LogsPattern) HasEstimatedCount() bool {
	return o != nil && o.EstimatedCount != nil
}

// SetEstimatedCount gets a reference to the given LogsPatternCountEstimate and assigns it to the EstimatedCount field.
func (o *LogsPattern) SetEstimatedCount(v LogsPatternCountEstimate) {
	o.EstimatedCount = &v
}

// GetEstimatedCountByTimeBucket returns the EstimatedCountByTimeBucket field value if set, zero value otherwise.
func (o *LogsPattern) GetEstimatedCountByTimeBucket() []LogsPatternCountEstimate {
	if o == nil || o.EstimatedCountByTimeBucket == nil {
		var ret []LogsPatternCountEstimate
		return ret
	}
	return o.EstimatedCountByTimeBucket
}

// GetEstimatedCountByTimeBucketOk returns a tuple with the EstimatedCountByTimeBucket field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetEstimatedCountByTimeBucketOk() (*[]LogsPatternCountEstimate, bool) {
	if o == nil || o.EstimatedCountByTimeBucket == nil {
		return nil, false
	}
	return &o.EstimatedCountByTimeBucket, true
}

// HasEstimatedCountByTimeBucket returns a boolean if a field has been set.
func (o *LogsPattern) HasEstimatedCountByTimeBucket() bool {
	return o != nil && o.EstimatedCountByTimeBucket != nil
}

// SetEstimatedCountByTimeBucket gets a reference to the given []LogsPatternCountEstimate and assigns it to the EstimatedCountByTimeBucket field.
func (o *LogsPattern) SetEstimatedCountByTimeBucket(v []LogsPatternCountEstimate) {
	o.EstimatedCountByTimeBucket = v
}

// GetFirstSeen returns the FirstSeen field value.
func (o *LogsPattern) GetFirstSeen() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.FirstSeen
}

// GetFirstSeenOk returns a tuple with the FirstSeen field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetFirstSeenOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FirstSeen, true
}

// SetFirstSeen sets field value.
func (o *LogsPattern) SetFirstSeen(v time.Time) {
	o.FirstSeen = v
}

// GetGroup returns the Group field value.
func (o *LogsPattern) GetGroup() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}
	return o.Group
}

// GetGroupOk returns a tuple with the Group field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetGroupOk() (*map[string]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Group, true
}

// SetGroup sets field value.
func (o *LogsPattern) SetGroup(v map[string]string) {
	o.Group = v
}

// GetLastSeen returns the LastSeen field value.
func (o *LogsPattern) GetLastSeen() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.LastSeen
}

// GetLastSeenOk returns a tuple with the LastSeen field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetLastSeenOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastSeen, true
}

// SetLastSeen sets field value.
func (o *LogsPattern) SetLastSeen(v time.Time) {
	o.LastSeen = v
}

// GetPattern returns the Pattern field value.
func (o *LogsPattern) GetPattern() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Pattern
}

// GetPatternOk returns a tuple with the Pattern field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetPatternOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Pattern, true
}

// SetPattern sets field value.
func (o *LogsPattern) SetPattern(v string) {
	o.Pattern = v
}

// GetPercentOfLogs returns the PercentOfLogs field value if set, zero value otherwise.
func (o *LogsPattern) GetPercentOfLogs() float64 {
	if o == nil || o.PercentOfLogs == nil {
		var ret float64
		return ret
	}
	return *o.PercentOfLogs
}

// GetPercentOfLogsOk returns a tuple with the PercentOfLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetPercentOfLogsOk() (*float64, bool) {
	if o == nil || o.PercentOfLogs == nil {
		return nil, false
	}
	return o.PercentOfLogs, true
}

// HasPercentOfLogs returns a boolean if a field has been set.
func (o *LogsPattern) HasPercentOfLogs() bool {
	return o != nil && o.PercentOfLogs != nil
}

// SetPercentOfLogs gets a reference to the given float64 and assigns it to the PercentOfLogs field.
func (o *LogsPattern) SetPercentOfLogs(v float64) {
	o.PercentOfLogs = &v
}

// GetQuery returns the Query field value.
func (o *LogsPattern) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *LogsPattern) SetQuery(v string) {
	o.Query = v
}

// GetRank returns the Rank field value.
func (o *LogsPattern) GetRank() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Rank
}

// GetRankOk returns a tuple with the Rank field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetRankOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Rank, true
}

// SetRank sets field value.
func (o *LogsPattern) SetRank(v int64) {
	o.Rank = v
}

// GetSampledCount returns the SampledCount field value.
func (o *LogsPattern) GetSampledCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.SampledCount
}

// GetSampledCountOk returns a tuple with the SampledCount field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetSampledCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SampledCount, true
}

// SetSampledCount sets field value.
func (o *LogsPattern) SetSampledCount(v int64) {
	o.SampledCount = v
}

// GetSampledCountByTimeBucket returns the SampledCountByTimeBucket field value.
func (o *LogsPattern) GetSampledCountByTimeBucket() []int64 {
	if o == nil {
		var ret []int64
		return ret
	}
	return o.SampledCountByTimeBucket
}

// GetSampledCountByTimeBucketOk returns a tuple with the SampledCountByTimeBucket field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetSampledCountByTimeBucketOk() (*[]int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SampledCountByTimeBucket, true
}

// SetSampledCountByTimeBucket sets field value.
func (o *LogsPattern) SetSampledCountByTimeBucket(v []int64) {
	o.SampledCountByTimeBucket = v
}

// GetSamples returns the Samples field value.
func (o *LogsPattern) GetSamples() []LogsPatternSample {
	if o == nil {
		var ret []LogsPatternSample
		return ret
	}
	return o.Samples
}

// GetSamplesOk returns a tuple with the Samples field value
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetSamplesOk() (*[]LogsPatternSample, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Samples, true
}

// SetSamples sets field value.
func (o *LogsPattern) SetSamples(v []LogsPatternSample) {
	o.Samples = v
}

// GetTopIndex returns the TopIndex field value if set, zero value otherwise.
func (o *LogsPattern) GetTopIndex() LogsPatternTopIndex {
	if o == nil || o.TopIndex == nil {
		var ret LogsPatternTopIndex
		return ret
	}
	return *o.TopIndex
}

// GetTopIndexOk returns a tuple with the TopIndex field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPattern) GetTopIndexOk() (*LogsPatternTopIndex, bool) {
	if o == nil || o.TopIndex == nil {
		return nil, false
	}
	return o.TopIndex, true
}

// HasTopIndex returns a boolean if a field has been set.
func (o *LogsPattern) HasTopIndex() bool {
	return o != nil && o.TopIndex != nil
}

// SetTopIndex gets a reference to the given LogsPatternTopIndex and assigns it to the TopIndex field.
func (o *LogsPattern) SetTopIndex(v LogsPatternTopIndex) {
	o.TopIndex = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPattern) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.EstimatedCount != nil {
		toSerialize["estimated_count"] = o.EstimatedCount
	}
	if o.EstimatedCountByTimeBucket != nil {
		toSerialize["estimated_count_by_time_bucket"] = o.EstimatedCountByTimeBucket
	}
	if o.FirstSeen.Nanosecond() == 0 {
		toSerialize["first_seen"] = o.FirstSeen.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["first_seen"] = o.FirstSeen.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["group"] = o.Group
	if o.LastSeen.Nanosecond() == 0 {
		toSerialize["last_seen"] = o.LastSeen.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["last_seen"] = o.LastSeen.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["pattern"] = o.Pattern
	if o.PercentOfLogs != nil {
		toSerialize["percent_of_logs"] = o.PercentOfLogs
	}
	toSerialize["query"] = o.Query
	toSerialize["rank"] = o.Rank
	toSerialize["sampled_count"] = o.SampledCount
	toSerialize["sampled_count_by_time_bucket"] = o.SampledCountByTimeBucket
	toSerialize["samples"] = o.Samples
	if o.TopIndex != nil {
		toSerialize["top_index"] = o.TopIndex
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPattern) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EstimatedCount             *LogsPatternCountEstimate  `json:"estimated_count,omitempty"`
		EstimatedCountByTimeBucket []LogsPatternCountEstimate `json:"estimated_count_by_time_bucket,omitempty"`
		FirstSeen                  *time.Time                 `json:"first_seen"`
		Group                      *map[string]string         `json:"group"`
		LastSeen                   *time.Time                 `json:"last_seen"`
		Pattern                    *string                    `json:"pattern"`
		PercentOfLogs              *float64                   `json:"percent_of_logs,omitempty"`
		Query                      *string                    `json:"query"`
		Rank                       *int64                     `json:"rank"`
		SampledCount               *int64                     `json:"sampled_count"`
		SampledCountByTimeBucket   *[]int64                   `json:"sampled_count_by_time_bucket"`
		Samples                    *[]LogsPatternSample       `json:"samples"`
		TopIndex                   *LogsPatternTopIndex       `json:"top_index,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FirstSeen == nil {
		return fmt.Errorf("required field first_seen missing")
	}
	if all.Group == nil {
		return fmt.Errorf("required field group missing")
	}
	if all.LastSeen == nil {
		return fmt.Errorf("required field last_seen missing")
	}
	if all.Pattern == nil {
		return fmt.Errorf("required field pattern missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.Rank == nil {
		return fmt.Errorf("required field rank missing")
	}
	if all.SampledCount == nil {
		return fmt.Errorf("required field sampled_count missing")
	}
	if all.SampledCountByTimeBucket == nil {
		return fmt.Errorf("required field sampled_count_by_time_bucket missing")
	}
	if all.Samples == nil {
		return fmt.Errorf("required field samples missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"estimated_count", "estimated_count_by_time_bucket", "first_seen", "group", "last_seen", "pattern", "percent_of_logs", "query", "rank", "sampled_count", "sampled_count_by_time_bucket", "samples", "top_index"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.EstimatedCount != nil && all.EstimatedCount.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.EstimatedCount = all.EstimatedCount
	o.EstimatedCountByTimeBucket = all.EstimatedCountByTimeBucket
	o.FirstSeen = *all.FirstSeen
	o.Group = *all.Group
	o.LastSeen = *all.LastSeen
	o.Pattern = *all.Pattern
	o.PercentOfLogs = all.PercentOfLogs
	o.Query = *all.Query
	o.Rank = *all.Rank
	o.SampledCount = *all.SampledCount
	o.SampledCountByTimeBucket = *all.SampledCountByTimeBucket
	o.Samples = *all.Samples
	if all.TopIndex != nil && all.TopIndex.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.TopIndex = all.TopIndex

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
