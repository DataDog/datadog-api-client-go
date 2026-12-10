// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepAttributes Attributes of a load sweep. The targets are the benchmark's when the sweep started.
type GpuBenchmarkSweepAttributes struct {
	// ID of the benchmark.
	BenchmarkId uuid.UUID `json:"benchmark_id"`
	// When a cancel of the sweep was requested.
	CancelRequestedAt *time.Time `json:"cancel_requested_at,omitempty"`
	// Concurrency levels, ascending and without repeats.
	ConcurrencyLevels []int64 `json:"concurrency_levels,omitempty"`
	// When the sweep started.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the user who started the sweep.
	CreatedBy string `json:"created_by"`
	// Version of the benchmark's run definition the sweep used.
	DefinitionVersion int64 `json:"definition_version"`
	// When the sweep reached a final status.
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	// Share of requests within the targets a step needs to pass.
	GoodputThreshold float64 `json:"goodput_threshold"`
	// Kind of sweep. `search` finds the highest concurrency whose share of requests within the targets reaches `goodput_threshold`, and needs targets; `curve` runs every concurrency in `concurrency_levels`.
	Kind GpuBenchmarkSweepKind `json:"kind"`
	// Highest concurrency of a search.
	MaxConcurrency *int64 `json:"max_concurrency,omitempty"`
	// Lowest concurrency of a search.
	MinConcurrency *int64 `json:"min_concurrency,omitempty"`
	// Why the sweep failed.
	Reason *string `json:"reason,omitempty"`
	// The highest concurrency within the targets.
	Result *GpuBenchmarkSweepResult `json:"result,omitempty"`
	// Status of a sweep.
	Status GpuBenchmarkSweepStatus `json:"status"`
	// Steps of the sweep. Only returned when getting a single sweep.
	Steps []GpuBenchmarkSweepStep `json:"steps,omitempty"`
	// Latency targets. A request within all of them counts as a good request. Zero or omitted means no target.
	Targets *GpuBenchmarkTargets `json:"targets,omitempty"`
	// Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSweepAttributes instantiates a new GpuBenchmarkSweepAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSweepAttributes(benchmarkId uuid.UUID, createdAt time.Time, createdBy string, definitionVersion int64, goodputThreshold float64, kind GpuBenchmarkSweepKind, status GpuBenchmarkSweepStatus, updatedAt time.Time) *GpuBenchmarkSweepAttributes {
	this := GpuBenchmarkSweepAttributes{}
	this.BenchmarkId = benchmarkId
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.DefinitionVersion = definitionVersion
	this.GoodputThreshold = goodputThreshold
	this.Kind = kind
	this.Status = status
	this.UpdatedAt = updatedAt
	return &this
}

// NewGpuBenchmarkSweepAttributesWithDefaults instantiates a new GpuBenchmarkSweepAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSweepAttributesWithDefaults() *GpuBenchmarkSweepAttributes {
	this := GpuBenchmarkSweepAttributes{}
	return &this
}

// GetBenchmarkId returns the BenchmarkId field value.
func (o *GpuBenchmarkSweepAttributes) GetBenchmarkId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.BenchmarkId
}

// GetBenchmarkIdOk returns a tuple with the BenchmarkId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetBenchmarkIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BenchmarkId, true
}

// SetBenchmarkId sets field value.
func (o *GpuBenchmarkSweepAttributes) SetBenchmarkId(v uuid.UUID) {
	o.BenchmarkId = v
}

// GetCancelRequestedAt returns the CancelRequestedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetCancelRequestedAt() time.Time {
	if o == nil || o.CancelRequestedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CancelRequestedAt
}

// GetCancelRequestedAtOk returns a tuple with the CancelRequestedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetCancelRequestedAtOk() (*time.Time, bool) {
	if o == nil || o.CancelRequestedAt == nil {
		return nil, false
	}
	return o.CancelRequestedAt, true
}

// HasCancelRequestedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasCancelRequestedAt() bool {
	return o != nil && o.CancelRequestedAt != nil
}

// SetCancelRequestedAt gets a reference to the given time.Time and assigns it to the CancelRequestedAt field.
func (o *GpuBenchmarkSweepAttributes) SetCancelRequestedAt(v time.Time) {
	o.CancelRequestedAt = &v
}

// GetConcurrencyLevels returns the ConcurrencyLevels field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetConcurrencyLevels() []int64 {
	if o == nil || o.ConcurrencyLevels == nil {
		var ret []int64
		return ret
	}
	return o.ConcurrencyLevels
}

// GetConcurrencyLevelsOk returns a tuple with the ConcurrencyLevels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetConcurrencyLevelsOk() (*[]int64, bool) {
	if o == nil || o.ConcurrencyLevels == nil {
		return nil, false
	}
	return &o.ConcurrencyLevels, true
}

// HasConcurrencyLevels returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasConcurrencyLevels() bool {
	return o != nil && o.ConcurrencyLevels != nil
}

// SetConcurrencyLevels gets a reference to the given []int64 and assigns it to the ConcurrencyLevels field.
func (o *GpuBenchmarkSweepAttributes) SetConcurrencyLevels(v []int64) {
	o.ConcurrencyLevels = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *GpuBenchmarkSweepAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *GpuBenchmarkSweepAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *GpuBenchmarkSweepAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *GpuBenchmarkSweepAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetDefinitionVersion returns the DefinitionVersion field value.
func (o *GpuBenchmarkSweepAttributes) GetDefinitionVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DefinitionVersion
}

// GetDefinitionVersionOk returns a tuple with the DefinitionVersion field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetDefinitionVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DefinitionVersion, true
}

// SetDefinitionVersion sets field value.
func (o *GpuBenchmarkSweepAttributes) SetDefinitionVersion(v int64) {
	o.DefinitionVersion = v
}

// GetFinishedAt returns the FinishedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetFinishedAt() time.Time {
	if o == nil || o.FinishedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.FinishedAt
}

// GetFinishedAtOk returns a tuple with the FinishedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetFinishedAtOk() (*time.Time, bool) {
	if o == nil || o.FinishedAt == nil {
		return nil, false
	}
	return o.FinishedAt, true
}

// HasFinishedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasFinishedAt() bool {
	return o != nil && o.FinishedAt != nil
}

// SetFinishedAt gets a reference to the given time.Time and assigns it to the FinishedAt field.
func (o *GpuBenchmarkSweepAttributes) SetFinishedAt(v time.Time) {
	o.FinishedAt = &v
}

// GetGoodputThreshold returns the GoodputThreshold field value.
func (o *GpuBenchmarkSweepAttributes) GetGoodputThreshold() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.GoodputThreshold
}

// GetGoodputThresholdOk returns a tuple with the GoodputThreshold field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetGoodputThresholdOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GoodputThreshold, true
}

// SetGoodputThreshold sets field value.
func (o *GpuBenchmarkSweepAttributes) SetGoodputThreshold(v float64) {
	o.GoodputThreshold = v
}

// GetKind returns the Kind field value.
func (o *GpuBenchmarkSweepAttributes) GetKind() GpuBenchmarkSweepKind {
	if o == nil {
		var ret GpuBenchmarkSweepKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetKindOk() (*GpuBenchmarkSweepKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *GpuBenchmarkSweepAttributes) SetKind(v GpuBenchmarkSweepKind) {
	o.Kind = v
}

// GetMaxConcurrency returns the MaxConcurrency field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetMaxConcurrency() int64 {
	if o == nil || o.MaxConcurrency == nil {
		var ret int64
		return ret
	}
	return *o.MaxConcurrency
}

// GetMaxConcurrencyOk returns a tuple with the MaxConcurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetMaxConcurrencyOk() (*int64, bool) {
	if o == nil || o.MaxConcurrency == nil {
		return nil, false
	}
	return o.MaxConcurrency, true
}

// HasMaxConcurrency returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasMaxConcurrency() bool {
	return o != nil && o.MaxConcurrency != nil
}

// SetMaxConcurrency gets a reference to the given int64 and assigns it to the MaxConcurrency field.
func (o *GpuBenchmarkSweepAttributes) SetMaxConcurrency(v int64) {
	o.MaxConcurrency = &v
}

// GetMinConcurrency returns the MinConcurrency field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetMinConcurrency() int64 {
	if o == nil || o.MinConcurrency == nil {
		var ret int64
		return ret
	}
	return *o.MinConcurrency
}

// GetMinConcurrencyOk returns a tuple with the MinConcurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetMinConcurrencyOk() (*int64, bool) {
	if o == nil || o.MinConcurrency == nil {
		return nil, false
	}
	return o.MinConcurrency, true
}

// HasMinConcurrency returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasMinConcurrency() bool {
	return o != nil && o.MinConcurrency != nil
}

// SetMinConcurrency gets a reference to the given int64 and assigns it to the MinConcurrency field.
func (o *GpuBenchmarkSweepAttributes) SetMinConcurrency(v int64) {
	o.MinConcurrency = &v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetReason() string {
	if o == nil || o.Reason == nil {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetReasonOk() (*string, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given string and assigns it to the Reason field.
func (o *GpuBenchmarkSweepAttributes) SetReason(v string) {
	o.Reason = &v
}

// GetResult returns the Result field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetResult() GpuBenchmarkSweepResult {
	if o == nil || o.Result == nil {
		var ret GpuBenchmarkSweepResult
		return ret
	}
	return *o.Result
}

// GetResultOk returns a tuple with the Result field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetResultOk() (*GpuBenchmarkSweepResult, bool) {
	if o == nil || o.Result == nil {
		return nil, false
	}
	return o.Result, true
}

// HasResult returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasResult() bool {
	return o != nil && o.Result != nil
}

// SetResult gets a reference to the given GpuBenchmarkSweepResult and assigns it to the Result field.
func (o *GpuBenchmarkSweepAttributes) SetResult(v GpuBenchmarkSweepResult) {
	o.Result = &v
}

// GetStatus returns the Status field value.
func (o *GpuBenchmarkSweepAttributes) GetStatus() GpuBenchmarkSweepStatus {
	if o == nil {
		var ret GpuBenchmarkSweepStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetStatusOk() (*GpuBenchmarkSweepStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *GpuBenchmarkSweepAttributes) SetStatus(v GpuBenchmarkSweepStatus) {
	o.Status = v
}

// GetSteps returns the Steps field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetSteps() []GpuBenchmarkSweepStep {
	if o == nil || o.Steps == nil {
		var ret []GpuBenchmarkSweepStep
		return ret
	}
	return o.Steps
}

// GetStepsOk returns a tuple with the Steps field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetStepsOk() (*[]GpuBenchmarkSweepStep, bool) {
	if o == nil || o.Steps == nil {
		return nil, false
	}
	return &o.Steps, true
}

// HasSteps returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasSteps() bool {
	return o != nil && o.Steps != nil
}

// SetSteps gets a reference to the given []GpuBenchmarkSweepStep and assigns it to the Steps field.
func (o *GpuBenchmarkSweepAttributes) SetSteps(v []GpuBenchmarkSweepStep) {
	o.Steps = v
}

// GetTargets returns the Targets field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepAttributes) GetTargets() GpuBenchmarkTargets {
	if o == nil || o.Targets == nil {
		var ret GpuBenchmarkTargets
		return ret
	}
	return *o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetTargetsOk() (*GpuBenchmarkTargets, bool) {
	if o == nil || o.Targets == nil {
		return nil, false
	}
	return o.Targets, true
}

// HasTargets returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepAttributes) HasTargets() bool {
	return o != nil && o.Targets != nil
}

// SetTargets gets a reference to the given GpuBenchmarkTargets and assigns it to the Targets field.
func (o *GpuBenchmarkSweepAttributes) SetTargets(v GpuBenchmarkTargets) {
	o.Targets = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *GpuBenchmarkSweepAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *GpuBenchmarkSweepAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSweepAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["benchmark_id"] = o.BenchmarkId
	if o.CancelRequestedAt != nil {
		if o.CancelRequestedAt.Nanosecond() == 0 {
			toSerialize["cancel_requested_at"] = o.CancelRequestedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["cancel_requested_at"] = o.CancelRequestedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.ConcurrencyLevels != nil {
		toSerialize["concurrency_levels"] = o.ConcurrencyLevels
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["definition_version"] = o.DefinitionVersion
	if o.FinishedAt != nil {
		if o.FinishedAt.Nanosecond() == 0 {
			toSerialize["finished_at"] = o.FinishedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["finished_at"] = o.FinishedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["goodput_threshold"] = o.GoodputThreshold
	toSerialize["kind"] = o.Kind
	if o.MaxConcurrency != nil {
		toSerialize["max_concurrency"] = o.MaxConcurrency
	}
	if o.MinConcurrency != nil {
		toSerialize["min_concurrency"] = o.MinConcurrency
	}
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	if o.Result != nil {
		toSerialize["result"] = o.Result
	}
	toSerialize["status"] = o.Status
	if o.Steps != nil {
		toSerialize["steps"] = o.Steps
	}
	if o.Targets != nil {
		toSerialize["targets"] = o.Targets
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSweepAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BenchmarkId       *uuid.UUID               `json:"benchmark_id"`
		CancelRequestedAt *time.Time               `json:"cancel_requested_at,omitempty"`
		ConcurrencyLevels []int64                  `json:"concurrency_levels,omitempty"`
		CreatedAt         *time.Time               `json:"created_at"`
		CreatedBy         *string                  `json:"created_by"`
		DefinitionVersion *int64                   `json:"definition_version"`
		FinishedAt        *time.Time               `json:"finished_at,omitempty"`
		GoodputThreshold  *float64                 `json:"goodput_threshold"`
		Kind              *GpuBenchmarkSweepKind   `json:"kind"`
		MaxConcurrency    *int64                   `json:"max_concurrency,omitempty"`
		MinConcurrency    *int64                   `json:"min_concurrency,omitempty"`
		Reason            *string                  `json:"reason,omitempty"`
		Result            *GpuBenchmarkSweepResult `json:"result,omitempty"`
		Status            *GpuBenchmarkSweepStatus `json:"status"`
		Steps             []GpuBenchmarkSweepStep  `json:"steps,omitempty"`
		Targets           *GpuBenchmarkTargets     `json:"targets,omitempty"`
		UpdatedAt         *time.Time               `json:"updated_at"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.BenchmarkId == nil {
		return fmt.Errorf("required field benchmark_id missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.DefinitionVersion == nil {
		return fmt.Errorf("required field definition_version missing")
	}
	if all.GoodputThreshold == nil {
		return fmt.Errorf("required field goodput_threshold missing")
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"benchmark_id", "cancel_requested_at", "concurrency_levels", "created_at", "created_by", "definition_version", "finished_at", "goodput_threshold", "kind", "max_concurrency", "min_concurrency", "reason", "result", "status", "steps", "targets", "updated_at"})
	} else {
		return err
	}

	hasInvalidField := false
	o.BenchmarkId = *all.BenchmarkId
	o.CancelRequestedAt = all.CancelRequestedAt
	o.ConcurrencyLevels = all.ConcurrencyLevels
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.DefinitionVersion = *all.DefinitionVersion
	o.FinishedAt = all.FinishedAt
	o.GoodputThreshold = *all.GoodputThreshold
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	o.MaxConcurrency = all.MaxConcurrency
	o.MinConcurrency = all.MinConcurrency
	o.Reason = all.Reason
	if all.Result != nil && all.Result.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Result = all.Result
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Steps = all.Steps
	if all.Targets != nil && all.Targets.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Targets = all.Targets
	o.UpdatedAt = *all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
