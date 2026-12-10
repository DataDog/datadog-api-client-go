// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSessionSummary The sessions replayed during the run's profiling phase, end to end. Only for runs that
// replay traces, with a scenario or a dataset. A session is a root session and the
// subagents it spawned, such as one agentic investigation. Only the completed sessions,
// those the end of a fixed-duration phase didn't cut, count in the durations and the
// rate.
type GpuBenchmarkSessionSummary struct {
	// Number of sessions completed.
	Completed int64 `json:"completed"`
	// Percentiles and mean of the end-to-end duration of the completed sessions, in seconds.
	E2eS GpuBenchmarkSessionDurationStats `json:"e2e_s"`
	// Sessions completed per hour.
	PerHour *float64 `json:"per_hour,omitempty"`
	// Number of sessions started.
	Started int64 `json:"started"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSessionSummary instantiates a new GpuBenchmarkSessionSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSessionSummary(completed int64, e2eS GpuBenchmarkSessionDurationStats, started int64) *GpuBenchmarkSessionSummary {
	this := GpuBenchmarkSessionSummary{}
	this.Completed = completed
	this.E2eS = e2eS
	this.Started = started
	return &this
}

// NewGpuBenchmarkSessionSummaryWithDefaults instantiates a new GpuBenchmarkSessionSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSessionSummaryWithDefaults() *GpuBenchmarkSessionSummary {
	this := GpuBenchmarkSessionSummary{}
	return &this
}

// GetCompleted returns the Completed field value.
func (o *GpuBenchmarkSessionSummary) GetCompleted() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Completed
}

// GetCompletedOk returns a tuple with the Completed field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionSummary) GetCompletedOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Completed, true
}

// SetCompleted sets field value.
func (o *GpuBenchmarkSessionSummary) SetCompleted(v int64) {
	o.Completed = v
}

// GetE2eS returns the E2eS field value.
func (o *GpuBenchmarkSessionSummary) GetE2eS() GpuBenchmarkSessionDurationStats {
	if o == nil {
		var ret GpuBenchmarkSessionDurationStats
		return ret
	}
	return o.E2eS
}

// GetE2eSOk returns a tuple with the E2eS field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionSummary) GetE2eSOk() (*GpuBenchmarkSessionDurationStats, bool) {
	if o == nil {
		return nil, false
	}
	return &o.E2eS, true
}

// SetE2eS sets field value.
func (o *GpuBenchmarkSessionSummary) SetE2eS(v GpuBenchmarkSessionDurationStats) {
	o.E2eS = v
}

// GetPerHour returns the PerHour field value if set, zero value otherwise.
func (o *GpuBenchmarkSessionSummary) GetPerHour() float64 {
	if o == nil || o.PerHour == nil {
		var ret float64
		return ret
	}
	return *o.PerHour
}

// GetPerHourOk returns a tuple with the PerHour field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionSummary) GetPerHourOk() (*float64, bool) {
	if o == nil || o.PerHour == nil {
		return nil, false
	}
	return o.PerHour, true
}

// HasPerHour returns a boolean if a field has been set.
func (o *GpuBenchmarkSessionSummary) HasPerHour() bool {
	return o != nil && o.PerHour != nil
}

// SetPerHour gets a reference to the given float64 and assigns it to the PerHour field.
func (o *GpuBenchmarkSessionSummary) SetPerHour(v float64) {
	o.PerHour = &v
}

// GetStarted returns the Started field value.
func (o *GpuBenchmarkSessionSummary) GetStarted() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Started
}

// GetStartedOk returns a tuple with the Started field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionSummary) GetStartedOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Started, true
}

// SetStarted sets field value.
func (o *GpuBenchmarkSessionSummary) SetStarted(v int64) {
	o.Started = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSessionSummary) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["completed"] = o.Completed
	toSerialize["e2e_s"] = o.E2eS
	if o.PerHour != nil {
		toSerialize["per_hour"] = o.PerHour
	}
	toSerialize["started"] = o.Started

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSessionSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Completed *int64                            `json:"completed"`
		E2eS      *GpuBenchmarkSessionDurationStats `json:"e2e_s"`
		PerHour   *float64                          `json:"per_hour,omitempty"`
		Started   *int64                            `json:"started"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Completed == nil {
		return fmt.Errorf("required field completed missing")
	}
	if all.E2eS == nil {
		return fmt.Errorf("required field e2e_s missing")
	}
	if all.Started == nil {
		return fmt.Errorf("required field started missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"completed", "e2e_s", "per_hour", "started"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Completed = *all.Completed
	if all.E2eS.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.E2eS = *all.E2eS
	o.PerHour = all.PerHour
	o.Started = *all.Started

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
