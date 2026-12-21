// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunSummary Results of a run, once recorded: latencies in milliseconds, throughput per second.
type GpuBenchmarkRunSummary struct {
	// Share of requests within the targets, from 0 to 1. Only set when the run has targets.
	GoodRequestFraction *float64 `json:"good_request_fraction,omitempty"`
	// Percentiles, mean and standard deviation of a latency over the successful requests, in milliseconds.
	ItlMs GpuBenchmarkLatencyStats `json:"itl_ms"`
	// Output tokens per second, across all requests.
	OutputTokenThroughput float64 `json:"output_token_throughput"`
	// Requests completed per second.
	RequestThroughput float64 `json:"request_throughput"`
	// The sessions replayed during the run's profiling phase, end to end. Only for runs that
	// replay traces, with a scenario or a dataset. A session is a root session and the
	// subagents it spawned, such as one agentic investigation. Only the completed sessions,
	// those the end of a fixed-duration phase didn't cut, count in the durations and the
	// rate.
	Sessions *GpuBenchmarkSessionSummary `json:"sessions,omitempty"`
	// Number of requests that succeeded, the samples behind the latency means and standard deviations.
	SuccessfulRequestCount *int64 `json:"successful_request_count,omitempty"`
	// Input and output tokens per second, across all requests.
	TotalTokenThroughput float64 `json:"total_token_throughput"`
	// Percentiles, mean and standard deviation of a latency over the successful requests, in milliseconds.
	TtftMs GpuBenchmarkLatencyStats `json:"ttft_ms"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkRunSummary instantiates a new GpuBenchmarkRunSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkRunSummary(itlMs GpuBenchmarkLatencyStats, outputTokenThroughput float64, requestThroughput float64, totalTokenThroughput float64, ttftMs GpuBenchmarkLatencyStats) *GpuBenchmarkRunSummary {
	this := GpuBenchmarkRunSummary{}
	this.ItlMs = itlMs
	this.OutputTokenThroughput = outputTokenThroughput
	this.RequestThroughput = requestThroughput
	this.TotalTokenThroughput = totalTokenThroughput
	this.TtftMs = ttftMs
	return &this
}

// NewGpuBenchmarkRunSummaryWithDefaults instantiates a new GpuBenchmarkRunSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkRunSummaryWithDefaults() *GpuBenchmarkRunSummary {
	this := GpuBenchmarkRunSummary{}
	return &this
}

// GetGoodRequestFraction returns the GoodRequestFraction field value if set, zero value otherwise.
func (o *GpuBenchmarkRunSummary) GetGoodRequestFraction() float64 {
	if o == nil || o.GoodRequestFraction == nil {
		var ret float64
		return ret
	}
	return *o.GoodRequestFraction
}

// GetGoodRequestFractionOk returns a tuple with the GoodRequestFraction field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetGoodRequestFractionOk() (*float64, bool) {
	if o == nil || o.GoodRequestFraction == nil {
		return nil, false
	}
	return o.GoodRequestFraction, true
}

// HasGoodRequestFraction returns a boolean if a field has been set.
func (o *GpuBenchmarkRunSummary) HasGoodRequestFraction() bool {
	return o != nil && o.GoodRequestFraction != nil
}

// SetGoodRequestFraction gets a reference to the given float64 and assigns it to the GoodRequestFraction field.
func (o *GpuBenchmarkRunSummary) SetGoodRequestFraction(v float64) {
	o.GoodRequestFraction = &v
}

// GetItlMs returns the ItlMs field value.
func (o *GpuBenchmarkRunSummary) GetItlMs() GpuBenchmarkLatencyStats {
	if o == nil {
		var ret GpuBenchmarkLatencyStats
		return ret
	}
	return o.ItlMs
}

// GetItlMsOk returns a tuple with the ItlMs field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetItlMsOk() (*GpuBenchmarkLatencyStats, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ItlMs, true
}

// SetItlMs sets field value.
func (o *GpuBenchmarkRunSummary) SetItlMs(v GpuBenchmarkLatencyStats) {
	o.ItlMs = v
}

// GetOutputTokenThroughput returns the OutputTokenThroughput field value.
func (o *GpuBenchmarkRunSummary) GetOutputTokenThroughput() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.OutputTokenThroughput
}

// GetOutputTokenThroughputOk returns a tuple with the OutputTokenThroughput field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetOutputTokenThroughputOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OutputTokenThroughput, true
}

// SetOutputTokenThroughput sets field value.
func (o *GpuBenchmarkRunSummary) SetOutputTokenThroughput(v float64) {
	o.OutputTokenThroughput = v
}

// GetRequestThroughput returns the RequestThroughput field value.
func (o *GpuBenchmarkRunSummary) GetRequestThroughput() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.RequestThroughput
}

// GetRequestThroughputOk returns a tuple with the RequestThroughput field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetRequestThroughputOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RequestThroughput, true
}

// SetRequestThroughput sets field value.
func (o *GpuBenchmarkRunSummary) SetRequestThroughput(v float64) {
	o.RequestThroughput = v
}

// GetSessions returns the Sessions field value if set, zero value otherwise.
func (o *GpuBenchmarkRunSummary) GetSessions() GpuBenchmarkSessionSummary {
	if o == nil || o.Sessions == nil {
		var ret GpuBenchmarkSessionSummary
		return ret
	}
	return *o.Sessions
}

// GetSessionsOk returns a tuple with the Sessions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetSessionsOk() (*GpuBenchmarkSessionSummary, bool) {
	if o == nil || o.Sessions == nil {
		return nil, false
	}
	return o.Sessions, true
}

// HasSessions returns a boolean if a field has been set.
func (o *GpuBenchmarkRunSummary) HasSessions() bool {
	return o != nil && o.Sessions != nil
}

// SetSessions gets a reference to the given GpuBenchmarkSessionSummary and assigns it to the Sessions field.
func (o *GpuBenchmarkRunSummary) SetSessions(v GpuBenchmarkSessionSummary) {
	o.Sessions = &v
}

// GetSuccessfulRequestCount returns the SuccessfulRequestCount field value if set, zero value otherwise.
func (o *GpuBenchmarkRunSummary) GetSuccessfulRequestCount() int64 {
	if o == nil || o.SuccessfulRequestCount == nil {
		var ret int64
		return ret
	}
	return *o.SuccessfulRequestCount
}

// GetSuccessfulRequestCountOk returns a tuple with the SuccessfulRequestCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetSuccessfulRequestCountOk() (*int64, bool) {
	if o == nil || o.SuccessfulRequestCount == nil {
		return nil, false
	}
	return o.SuccessfulRequestCount, true
}

// HasSuccessfulRequestCount returns a boolean if a field has been set.
func (o *GpuBenchmarkRunSummary) HasSuccessfulRequestCount() bool {
	return o != nil && o.SuccessfulRequestCount != nil
}

// SetSuccessfulRequestCount gets a reference to the given int64 and assigns it to the SuccessfulRequestCount field.
func (o *GpuBenchmarkRunSummary) SetSuccessfulRequestCount(v int64) {
	o.SuccessfulRequestCount = &v
}

// GetTotalTokenThroughput returns the TotalTokenThroughput field value.
func (o *GpuBenchmarkRunSummary) GetTotalTokenThroughput() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.TotalTokenThroughput
}

// GetTotalTokenThroughputOk returns a tuple with the TotalTokenThroughput field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetTotalTokenThroughputOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalTokenThroughput, true
}

// SetTotalTokenThroughput sets field value.
func (o *GpuBenchmarkRunSummary) SetTotalTokenThroughput(v float64) {
	o.TotalTokenThroughput = v
}

// GetTtftMs returns the TtftMs field value.
func (o *GpuBenchmarkRunSummary) GetTtftMs() GpuBenchmarkLatencyStats {
	if o == nil {
		var ret GpuBenchmarkLatencyStats
		return ret
	}
	return o.TtftMs
}

// GetTtftMsOk returns a tuple with the TtftMs field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunSummary) GetTtftMsOk() (*GpuBenchmarkLatencyStats, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TtftMs, true
}

// SetTtftMs sets field value.
func (o *GpuBenchmarkRunSummary) SetTtftMs(v GpuBenchmarkLatencyStats) {
	o.TtftMs = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkRunSummary) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.GoodRequestFraction != nil {
		toSerialize["good_request_fraction"] = o.GoodRequestFraction
	}
	toSerialize["itl_ms"] = o.ItlMs
	toSerialize["output_token_throughput"] = o.OutputTokenThroughput
	toSerialize["request_throughput"] = o.RequestThroughput
	if o.Sessions != nil {
		toSerialize["sessions"] = o.Sessions
	}
	if o.SuccessfulRequestCount != nil {
		toSerialize["successful_request_count"] = o.SuccessfulRequestCount
	}
	toSerialize["total_token_throughput"] = o.TotalTokenThroughput
	toSerialize["ttft_ms"] = o.TtftMs

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkRunSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		GoodRequestFraction    *float64                    `json:"good_request_fraction,omitempty"`
		ItlMs                  *GpuBenchmarkLatencyStats   `json:"itl_ms"`
		OutputTokenThroughput  *float64                    `json:"output_token_throughput"`
		RequestThroughput      *float64                    `json:"request_throughput"`
		Sessions               *GpuBenchmarkSessionSummary `json:"sessions,omitempty"`
		SuccessfulRequestCount *int64                      `json:"successful_request_count,omitempty"`
		TotalTokenThroughput   *float64                    `json:"total_token_throughput"`
		TtftMs                 *GpuBenchmarkLatencyStats   `json:"ttft_ms"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ItlMs == nil {
		return fmt.Errorf("required field itl_ms missing")
	}
	if all.OutputTokenThroughput == nil {
		return fmt.Errorf("required field output_token_throughput missing")
	}
	if all.RequestThroughput == nil {
		return fmt.Errorf("required field request_throughput missing")
	}
	if all.TotalTokenThroughput == nil {
		return fmt.Errorf("required field total_token_throughput missing")
	}
	if all.TtftMs == nil {
		return fmt.Errorf("required field ttft_ms missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"good_request_fraction", "itl_ms", "output_token_throughput", "request_throughput", "sessions", "successful_request_count", "total_token_throughput", "ttft_ms"})
	} else {
		return err
	}

	hasInvalidField := false
	o.GoodRequestFraction = all.GoodRequestFraction
	if all.ItlMs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ItlMs = *all.ItlMs
	o.OutputTokenThroughput = *all.OutputTokenThroughput
	o.RequestThroughput = *all.RequestThroughput
	if all.Sessions != nil && all.Sessions.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sessions = all.Sessions
	o.SuccessfulRequestCount = all.SuccessfulRequestCount
	o.TotalTokenThroughput = *all.TotalTokenThroughput
	if all.TtftMs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.TtftMs = *all.TtftMs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
