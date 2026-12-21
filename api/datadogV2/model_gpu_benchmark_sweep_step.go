// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepStep One run of a sweep.
type GpuBenchmarkSweepStep struct {
	// Concurrency of the step.
	Concurrency int64 `json:"concurrency"`
	// Estimated cost of the GPUs serving the run, at the run's load: every GPU of the
	// deployment as the run started (or else the benchmark's declared GPUs) counts for the
	// whole time, and input tokens, CPU, networking, storage and idle time are left out. Set
	// only when every GPU has a price: the benchmark's `gpu.hour_price_usd`, a Cloud Cost
	// Management catalog price, or a list price. Computed when the run is read, so price updates
	// apply to past runs.
	Cost *GpuBenchmarkCost `json:"cost,omitempty"`
	// Number of GPUs of the deployment when the run started, from its configuration, or else from the benchmark's declared `gpu.count` when the run has no captured configuration.
	GpuCount *int64 `json:"gpu_count,omitempty"`
	// Whether the step met the targets. Omitted until the run has a result, and on a sweep without targets.
	Passed *bool `json:"passed,omitempty"`
	// ID of the step's run.
	RunId uuid.UUID `json:"run_id"`
	// Status of a run. `queued`, `applying`, `running` and `collecting` are in progress; `completed`, `cancelled`, `failed`, `invalid` and `timeout` are final.
	Status GpuBenchmarkRunStatus `json:"status"`
	// Results of a run, once recorded: latencies in milliseconds, throughput per second.
	Summary *GpuBenchmarkRunSummary `json:"summary,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSweepStep instantiates a new GpuBenchmarkSweepStep object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSweepStep(concurrency int64, runId uuid.UUID, status GpuBenchmarkRunStatus) *GpuBenchmarkSweepStep {
	this := GpuBenchmarkSweepStep{}
	this.Concurrency = concurrency
	this.RunId = runId
	this.Status = status
	return &this
}

// NewGpuBenchmarkSweepStepWithDefaults instantiates a new GpuBenchmarkSweepStep object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSweepStepWithDefaults() *GpuBenchmarkSweepStep {
	this := GpuBenchmarkSweepStep{}
	return &this
}

// GetConcurrency returns the Concurrency field value.
func (o *GpuBenchmarkSweepStep) GetConcurrency() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Concurrency
}

// GetConcurrencyOk returns a tuple with the Concurrency field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetConcurrencyOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Concurrency, true
}

// SetConcurrency sets field value.
func (o *GpuBenchmarkSweepStep) SetConcurrency(v int64) {
	o.Concurrency = v
}

// GetCost returns the Cost field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepStep) GetCost() GpuBenchmarkCost {
	if o == nil || o.Cost == nil {
		var ret GpuBenchmarkCost
		return ret
	}
	return *o.Cost
}

// GetCostOk returns a tuple with the Cost field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetCostOk() (*GpuBenchmarkCost, bool) {
	if o == nil || o.Cost == nil {
		return nil, false
	}
	return o.Cost, true
}

// HasCost returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepStep) HasCost() bool {
	return o != nil && o.Cost != nil
}

// SetCost gets a reference to the given GpuBenchmarkCost and assigns it to the Cost field.
func (o *GpuBenchmarkSweepStep) SetCost(v GpuBenchmarkCost) {
	o.Cost = &v
}

// GetGpuCount returns the GpuCount field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepStep) GetGpuCount() int64 {
	if o == nil || o.GpuCount == nil {
		var ret int64
		return ret
	}
	return *o.GpuCount
}

// GetGpuCountOk returns a tuple with the GpuCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetGpuCountOk() (*int64, bool) {
	if o == nil || o.GpuCount == nil {
		return nil, false
	}
	return o.GpuCount, true
}

// HasGpuCount returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepStep) HasGpuCount() bool {
	return o != nil && o.GpuCount != nil
}

// SetGpuCount gets a reference to the given int64 and assigns it to the GpuCount field.
func (o *GpuBenchmarkSweepStep) SetGpuCount(v int64) {
	o.GpuCount = &v
}

// GetPassed returns the Passed field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepStep) GetPassed() bool {
	if o == nil || o.Passed == nil {
		var ret bool
		return ret
	}
	return *o.Passed
}

// GetPassedOk returns a tuple with the Passed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetPassedOk() (*bool, bool) {
	if o == nil || o.Passed == nil {
		return nil, false
	}
	return o.Passed, true
}

// HasPassed returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepStep) HasPassed() bool {
	return o != nil && o.Passed != nil
}

// SetPassed gets a reference to the given bool and assigns it to the Passed field.
func (o *GpuBenchmarkSweepStep) SetPassed(v bool) {
	o.Passed = &v
}

// GetRunId returns the RunId field value.
func (o *GpuBenchmarkSweepStep) GetRunId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.RunId
}

// GetRunIdOk returns a tuple with the RunId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetRunIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RunId, true
}

// SetRunId sets field value.
func (o *GpuBenchmarkSweepStep) SetRunId(v uuid.UUID) {
	o.RunId = v
}

// GetStatus returns the Status field value.
func (o *GpuBenchmarkSweepStep) GetStatus() GpuBenchmarkRunStatus {
	if o == nil {
		var ret GpuBenchmarkRunStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetStatusOk() (*GpuBenchmarkRunStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *GpuBenchmarkSweepStep) SetStatus(v GpuBenchmarkRunStatus) {
	o.Status = v
}

// GetSummary returns the Summary field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepStep) GetSummary() GpuBenchmarkRunSummary {
	if o == nil || o.Summary == nil {
		var ret GpuBenchmarkRunSummary
		return ret
	}
	return *o.Summary
}

// GetSummaryOk returns a tuple with the Summary field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepStep) GetSummaryOk() (*GpuBenchmarkRunSummary, bool) {
	if o == nil || o.Summary == nil {
		return nil, false
	}
	return o.Summary, true
}

// HasSummary returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepStep) HasSummary() bool {
	return o != nil && o.Summary != nil
}

// SetSummary gets a reference to the given GpuBenchmarkRunSummary and assigns it to the Summary field.
func (o *GpuBenchmarkSweepStep) SetSummary(v GpuBenchmarkRunSummary) {
	o.Summary = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSweepStep) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["concurrency"] = o.Concurrency
	if o.Cost != nil {
		toSerialize["cost"] = o.Cost
	}
	if o.GpuCount != nil {
		toSerialize["gpu_count"] = o.GpuCount
	}
	if o.Passed != nil {
		toSerialize["passed"] = o.Passed
	}
	toSerialize["run_id"] = o.RunId
	toSerialize["status"] = o.Status
	if o.Summary != nil {
		toSerialize["summary"] = o.Summary
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSweepStep) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Concurrency *int64                  `json:"concurrency"`
		Cost        *GpuBenchmarkCost       `json:"cost,omitempty"`
		GpuCount    *int64                  `json:"gpu_count,omitempty"`
		Passed      *bool                   `json:"passed,omitempty"`
		RunId       *uuid.UUID              `json:"run_id"`
		Status      *GpuBenchmarkRunStatus  `json:"status"`
		Summary     *GpuBenchmarkRunSummary `json:"summary,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Concurrency == nil {
		return fmt.Errorf("required field concurrency missing")
	}
	if all.RunId == nil {
		return fmt.Errorf("required field run_id missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"concurrency", "cost", "gpu_count", "passed", "run_id", "status", "summary"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Concurrency = *all.Concurrency
	if all.Cost != nil && all.Cost.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Cost = all.Cost
	o.GpuCount = all.GpuCount
	o.Passed = all.Passed
	o.RunId = *all.RunId
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	if all.Summary != nil && all.Summary.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Summary = all.Summary

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
