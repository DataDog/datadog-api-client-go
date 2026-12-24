// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryAttributes Status and results of a logs patterns query.
type LogsPatternsQueryAttributes struct {
	// Number of logs matching the query.
	LogCount *int64 `json:"log_count,omitempty"`
	// Number of patterns found, including the ones not returned in `patterns`.
	PatternCount *int64 `json:"pattern_count,omitempty"`
	// Patterns, from the most to the least frequent.
	Patterns []LogsPattern `json:"patterns,omitempty"`
	// How the sample used to compute the patterns relates to all matching logs. Only returned
	// when `options.scaled` is `true`.
	Sampling *LogsPatternsQuerySampling `json:"sampling,omitempty"`
	// Execution status of the query. While it is `running`, poll the query to get more
	// complete results.
	Status LogsPatternsQueryStatus `json:"status"`
	// Time range of the query, with relative bounds such as `now-15m` resolved when the query
	// started. The time buckets split it into equal intervals: with `n` buckets, bucket `i`
	// (from `0`) starts at `from + i * (to - from) / n`.
	TimeRange LogsPatternsQueryTimeRange `json:"time_range"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternsQueryAttributes instantiates a new LogsPatternsQueryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternsQueryAttributes(status LogsPatternsQueryStatus, timeRange LogsPatternsQueryTimeRange) *LogsPatternsQueryAttributes {
	this := LogsPatternsQueryAttributes{}
	this.Status = status
	this.TimeRange = timeRange
	return &this
}

// NewLogsPatternsQueryAttributesWithDefaults instantiates a new LogsPatternsQueryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternsQueryAttributesWithDefaults() *LogsPatternsQueryAttributes {
	this := LogsPatternsQueryAttributes{}
	return &this
}

// GetLogCount returns the LogCount field value if set, zero value otherwise.
func (o *LogsPatternsQueryAttributes) GetLogCount() int64 {
	if o == nil || o.LogCount == nil {
		var ret int64
		return ret
	}
	return *o.LogCount
}

// GetLogCountOk returns a tuple with the LogCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryAttributes) GetLogCountOk() (*int64, bool) {
	if o == nil || o.LogCount == nil {
		return nil, false
	}
	return o.LogCount, true
}

// HasLogCount returns a boolean if a field has been set.
func (o *LogsPatternsQueryAttributes) HasLogCount() bool {
	return o != nil && o.LogCount != nil
}

// SetLogCount gets a reference to the given int64 and assigns it to the LogCount field.
func (o *LogsPatternsQueryAttributes) SetLogCount(v int64) {
	o.LogCount = &v
}

// GetPatternCount returns the PatternCount field value if set, zero value otherwise.
func (o *LogsPatternsQueryAttributes) GetPatternCount() int64 {
	if o == nil || o.PatternCount == nil {
		var ret int64
		return ret
	}
	return *o.PatternCount
}

// GetPatternCountOk returns a tuple with the PatternCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryAttributes) GetPatternCountOk() (*int64, bool) {
	if o == nil || o.PatternCount == nil {
		return nil, false
	}
	return o.PatternCount, true
}

// HasPatternCount returns a boolean if a field has been set.
func (o *LogsPatternsQueryAttributes) HasPatternCount() bool {
	return o != nil && o.PatternCount != nil
}

// SetPatternCount gets a reference to the given int64 and assigns it to the PatternCount field.
func (o *LogsPatternsQueryAttributes) SetPatternCount(v int64) {
	o.PatternCount = &v
}

// GetPatterns returns the Patterns field value if set, zero value otherwise.
func (o *LogsPatternsQueryAttributes) GetPatterns() []LogsPattern {
	if o == nil || o.Patterns == nil {
		var ret []LogsPattern
		return ret
	}
	return o.Patterns
}

// GetPatternsOk returns a tuple with the Patterns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryAttributes) GetPatternsOk() (*[]LogsPattern, bool) {
	if o == nil || o.Patterns == nil {
		return nil, false
	}
	return &o.Patterns, true
}

// HasPatterns returns a boolean if a field has been set.
func (o *LogsPatternsQueryAttributes) HasPatterns() bool {
	return o != nil && o.Patterns != nil
}

// SetPatterns gets a reference to the given []LogsPattern and assigns it to the Patterns field.
func (o *LogsPatternsQueryAttributes) SetPatterns(v []LogsPattern) {
	o.Patterns = v
}

// GetSampling returns the Sampling field value if set, zero value otherwise.
func (o *LogsPatternsQueryAttributes) GetSampling() LogsPatternsQuerySampling {
	if o == nil || o.Sampling == nil {
		var ret LogsPatternsQuerySampling
		return ret
	}
	return *o.Sampling
}

// GetSamplingOk returns a tuple with the Sampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryAttributes) GetSamplingOk() (*LogsPatternsQuerySampling, bool) {
	if o == nil || o.Sampling == nil {
		return nil, false
	}
	return o.Sampling, true
}

// HasSampling returns a boolean if a field has been set.
func (o *LogsPatternsQueryAttributes) HasSampling() bool {
	return o != nil && o.Sampling != nil
}

// SetSampling gets a reference to the given LogsPatternsQuerySampling and assigns it to the Sampling field.
func (o *LogsPatternsQueryAttributes) SetSampling(v LogsPatternsQuerySampling) {
	o.Sampling = &v
}

// GetStatus returns the Status field value.
func (o *LogsPatternsQueryAttributes) GetStatus() LogsPatternsQueryStatus {
	if o == nil {
		var ret LogsPatternsQueryStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryAttributes) GetStatusOk() (*LogsPatternsQueryStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *LogsPatternsQueryAttributes) SetStatus(v LogsPatternsQueryStatus) {
	o.Status = v
}

// GetTimeRange returns the TimeRange field value.
func (o *LogsPatternsQueryAttributes) GetTimeRange() LogsPatternsQueryTimeRange {
	if o == nil {
		var ret LogsPatternsQueryTimeRange
		return ret
	}
	return o.TimeRange
}

// GetTimeRangeOk returns a tuple with the TimeRange field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryAttributes) GetTimeRangeOk() (*LogsPatternsQueryTimeRange, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TimeRange, true
}

// SetTimeRange sets field value.
func (o *LogsPatternsQueryAttributes) SetTimeRange(v LogsPatternsQueryTimeRange) {
	o.TimeRange = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternsQueryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.LogCount != nil {
		toSerialize["log_count"] = o.LogCount
	}
	if o.PatternCount != nil {
		toSerialize["pattern_count"] = o.PatternCount
	}
	if o.Patterns != nil {
		toSerialize["patterns"] = o.Patterns
	}
	if o.Sampling != nil {
		toSerialize["sampling"] = o.Sampling
	}
	toSerialize["status"] = o.Status
	toSerialize["time_range"] = o.TimeRange

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternsQueryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		LogCount     *int64                      `json:"log_count,omitempty"`
		PatternCount *int64                      `json:"pattern_count,omitempty"`
		Patterns     []LogsPattern               `json:"patterns,omitempty"`
		Sampling     *LogsPatternsQuerySampling  `json:"sampling,omitempty"`
		Status       *LogsPatternsQueryStatus    `json:"status"`
		TimeRange    *LogsPatternsQueryTimeRange `json:"time_range"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.TimeRange == nil {
		return fmt.Errorf("required field time_range missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"log_count", "pattern_count", "patterns", "sampling", "status", "time_range"})
	} else {
		return err
	}

	hasInvalidField := false
	o.LogCount = all.LogCount
	o.PatternCount = all.PatternCount
	o.Patterns = all.Patterns
	if all.Sampling != nil && all.Sampling.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sampling = all.Sampling
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	if all.TimeRange.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.TimeRange = *all.TimeRange

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
