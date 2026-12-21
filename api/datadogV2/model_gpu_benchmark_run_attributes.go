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

// GpuBenchmarkRunAttributes Attributes of a GPU benchmark run. The endpoint, location, workload, deployment, tags and GPUs are the benchmark's when the run started.
type GpuBenchmarkRunAttributes struct {
	// ID of the benchmark.
	BenchmarkId uuid.UUID `json:"benchmark_id"`
	// When a cancel of the run was requested.
	CancelRequestedAt *time.Time `json:"cancel_requested_at,omitempty"`
	// Estimated cost of the GPUs serving the run, at the run's load: every GPU of the
	// deployment as the run started (or else the benchmark's declared GPUs) counts for the
	// whole time, and input tokens, CPU, networking, storage and idle time are left out. Set
	// only when every GPU has a price: the benchmark's `gpu.hour_price_usd`, a Cloud Cost
	// Management catalog price, or a list price. Computed when the run is read, so price updates
	// apply to past runs.
	Cost *GpuBenchmarkCost `json:"cost,omitempty"`
	// When the run started.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the user who started the run.
	CreatedBy string `json:"created_by"`
	// Version of the benchmark's run definition the run used.
	DefinitionVersion int64 `json:"definition_version"`
	// The model deployment behind the endpoint, as GPU Monitoring identifies it. Runs record it, so runs of different benchmarks can be compared by deployment. Not part of the run definition.
	Deployment *GpuBenchmarkDeployment `json:"deployment,omitempty"`
	// How the run's deployment was configured, read from your Datadog data when the run started and when it ended. A phase is omitted until it is captured. Only returned when getting a single run.
	DeploymentConfig *GpuBenchmarkDeploymentConfig `json:"deployment_config,omitempty"`
	// The OpenAI-compatible chat completions endpoint under test.
	Endpoint GpuBenchmarkEndpoint `json:"endpoint"`
	// When the run reached a final status.
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	// The GPUs behind the endpoint, as the benchmark declares them, for endpoints whose
	// deployment configuration GPU Monitoring can't read, such as a hosted API. Sweep steps
	// count GPUs from `count` when a run has no captured configuration, and runs are tagged
	// `gpu_type` with `type`. Not part of the run definition. On update, it replaces the
	// declared GPUs as a whole, and `{}` clears them.
	Gpu *GpuBenchmarkGpu `json:"gpu,omitempty"`
	// When an imported run was imported. Its `created_at` and `finished_at` are when it ran.
	ImportedAt *time.Time `json:"imported_at,omitempty"`
	// Where runs execute. Part of the run definition.
	Location GpuBenchmarkLocation `json:"location"`
	// The run is stopped if it lasts longer.
	MaxDurationSeconds int64 `json:"max_duration_seconds"`
	// Why the run failed, was invalid or timed out.
	Reason *string `json:"reason,omitempty"`
	// Who ran the run: `datadog` from Datadog's infrastructure, `cluster` in your cluster through its Private Action Runner, or `imported`: run by you and imported from its AIPerf summary.
	Source *GpuBenchmarkRunSource `json:"source,omitempty"`
	// Status of a run. `queued`, `applying`, `running` and `collecting` are in progress; `completed`, `cancelled`, `failed`, `invalid` and `timeout` are final.
	Status GpuBenchmarkRunStatus `json:"status"`
	// Results of a run, once recorded: latencies in milliseconds, throughput per second.
	Summary *GpuBenchmarkRunSummary `json:"summary,omitempty"`
	// ID of the sweep the run is a step of.
	SweepId *uuid.UUID `json:"sweep_id,omitempty"`
	// Tags added to the metrics of the benchmark's runs: at most 20 `key:value` tags, of at
	// most 200 characters each, with one tag per key. Keys start with a lowercase letter,
	// followed by lowercase letters, digits, `_`, `-`, `.` or `/`. Keys that runs already
	// carry are rejected: `run_id`, `benchmark`, `benchmark_id`, `model`, `concurrency`,
	// `streaming`, `phase`, `sweep_id`, `org_id`, `dynamo_graph_deployment`, `app`,
	// `service`, `env`, `kube_namespace`, `datacenter`, `inference_source` and `gpu_type`.
	// Not part of the run definition. On update, they replace the stored tags as a whole, and
	// `[]` removes them.
	Tags []string `json:"tags,omitempty"`
	// Latency targets. A request within all of them counts as a good request. Zero or omitted means no target.
	Targets *GpuBenchmarkTargets `json:"targets,omitempty"`
	// Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// The run compared with its benchmark's baseline or previous run. Only returned with a single run that has results.
	Verdict *GpuBenchmarkRunVerdict `json:"verdict,omitempty"`
	// The traffic of a run: synthetic prompts, a scenario, or the organization's own dataset. Part of the run definition. On update, it replaces the stored workload as a whole.
	Workload GpuBenchmarkWorkload `json:"workload"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkRunAttributes instantiates a new GpuBenchmarkRunAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkRunAttributes(benchmarkId uuid.UUID, createdAt time.Time, createdBy string, definitionVersion int64, endpoint GpuBenchmarkEndpoint, location GpuBenchmarkLocation, maxDurationSeconds int64, status GpuBenchmarkRunStatus, updatedAt time.Time, workload GpuBenchmarkWorkload) *GpuBenchmarkRunAttributes {
	this := GpuBenchmarkRunAttributes{}
	this.BenchmarkId = benchmarkId
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.DefinitionVersion = definitionVersion
	this.Endpoint = endpoint
	this.Location = location
	this.MaxDurationSeconds = maxDurationSeconds
	this.Status = status
	this.UpdatedAt = updatedAt
	this.Workload = workload
	return &this
}

// NewGpuBenchmarkRunAttributesWithDefaults instantiates a new GpuBenchmarkRunAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkRunAttributesWithDefaults() *GpuBenchmarkRunAttributes {
	this := GpuBenchmarkRunAttributes{}
	return &this
}

// GetBenchmarkId returns the BenchmarkId field value.
func (o *GpuBenchmarkRunAttributes) GetBenchmarkId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.BenchmarkId
}

// GetBenchmarkIdOk returns a tuple with the BenchmarkId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetBenchmarkIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BenchmarkId, true
}

// SetBenchmarkId sets field value.
func (o *GpuBenchmarkRunAttributes) SetBenchmarkId(v uuid.UUID) {
	o.BenchmarkId = v
}

// GetCancelRequestedAt returns the CancelRequestedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetCancelRequestedAt() time.Time {
	if o == nil || o.CancelRequestedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CancelRequestedAt
}

// GetCancelRequestedAtOk returns a tuple with the CancelRequestedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetCancelRequestedAtOk() (*time.Time, bool) {
	if o == nil || o.CancelRequestedAt == nil {
		return nil, false
	}
	return o.CancelRequestedAt, true
}

// HasCancelRequestedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasCancelRequestedAt() bool {
	return o != nil && o.CancelRequestedAt != nil
}

// SetCancelRequestedAt gets a reference to the given time.Time and assigns it to the CancelRequestedAt field.
func (o *GpuBenchmarkRunAttributes) SetCancelRequestedAt(v time.Time) {
	o.CancelRequestedAt = &v
}

// GetCost returns the Cost field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetCost() GpuBenchmarkCost {
	if o == nil || o.Cost == nil {
		var ret GpuBenchmarkCost
		return ret
	}
	return *o.Cost
}

// GetCostOk returns a tuple with the Cost field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetCostOk() (*GpuBenchmarkCost, bool) {
	if o == nil || o.Cost == nil {
		return nil, false
	}
	return o.Cost, true
}

// HasCost returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasCost() bool {
	return o != nil && o.Cost != nil
}

// SetCost gets a reference to the given GpuBenchmarkCost and assigns it to the Cost field.
func (o *GpuBenchmarkRunAttributes) SetCost(v GpuBenchmarkCost) {
	o.Cost = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *GpuBenchmarkRunAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *GpuBenchmarkRunAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *GpuBenchmarkRunAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *GpuBenchmarkRunAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetDefinitionVersion returns the DefinitionVersion field value.
func (o *GpuBenchmarkRunAttributes) GetDefinitionVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DefinitionVersion
}

// GetDefinitionVersionOk returns a tuple with the DefinitionVersion field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetDefinitionVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DefinitionVersion, true
}

// SetDefinitionVersion sets field value.
func (o *GpuBenchmarkRunAttributes) SetDefinitionVersion(v int64) {
	o.DefinitionVersion = v
}

// GetDeployment returns the Deployment field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetDeployment() GpuBenchmarkDeployment {
	if o == nil || o.Deployment == nil {
		var ret GpuBenchmarkDeployment
		return ret
	}
	return *o.Deployment
}

// GetDeploymentOk returns a tuple with the Deployment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetDeploymentOk() (*GpuBenchmarkDeployment, bool) {
	if o == nil || o.Deployment == nil {
		return nil, false
	}
	return o.Deployment, true
}

// HasDeployment returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasDeployment() bool {
	return o != nil && o.Deployment != nil
}

// SetDeployment gets a reference to the given GpuBenchmarkDeployment and assigns it to the Deployment field.
func (o *GpuBenchmarkRunAttributes) SetDeployment(v GpuBenchmarkDeployment) {
	o.Deployment = &v
}

// GetDeploymentConfig returns the DeploymentConfig field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetDeploymentConfig() GpuBenchmarkDeploymentConfig {
	if o == nil || o.DeploymentConfig == nil {
		var ret GpuBenchmarkDeploymentConfig
		return ret
	}
	return *o.DeploymentConfig
}

// GetDeploymentConfigOk returns a tuple with the DeploymentConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetDeploymentConfigOk() (*GpuBenchmarkDeploymentConfig, bool) {
	if o == nil || o.DeploymentConfig == nil {
		return nil, false
	}
	return o.DeploymentConfig, true
}

// HasDeploymentConfig returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasDeploymentConfig() bool {
	return o != nil && o.DeploymentConfig != nil
}

// SetDeploymentConfig gets a reference to the given GpuBenchmarkDeploymentConfig and assigns it to the DeploymentConfig field.
func (o *GpuBenchmarkRunAttributes) SetDeploymentConfig(v GpuBenchmarkDeploymentConfig) {
	o.DeploymentConfig = &v
}

// GetEndpoint returns the Endpoint field value.
func (o *GpuBenchmarkRunAttributes) GetEndpoint() GpuBenchmarkEndpoint {
	if o == nil {
		var ret GpuBenchmarkEndpoint
		return ret
	}
	return o.Endpoint
}

// GetEndpointOk returns a tuple with the Endpoint field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetEndpointOk() (*GpuBenchmarkEndpoint, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Endpoint, true
}

// SetEndpoint sets field value.
func (o *GpuBenchmarkRunAttributes) SetEndpoint(v GpuBenchmarkEndpoint) {
	o.Endpoint = v
}

// GetFinishedAt returns the FinishedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetFinishedAt() time.Time {
	if o == nil || o.FinishedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.FinishedAt
}

// GetFinishedAtOk returns a tuple with the FinishedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetFinishedAtOk() (*time.Time, bool) {
	if o == nil || o.FinishedAt == nil {
		return nil, false
	}
	return o.FinishedAt, true
}

// HasFinishedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasFinishedAt() bool {
	return o != nil && o.FinishedAt != nil
}

// SetFinishedAt gets a reference to the given time.Time and assigns it to the FinishedAt field.
func (o *GpuBenchmarkRunAttributes) SetFinishedAt(v time.Time) {
	o.FinishedAt = &v
}

// GetGpu returns the Gpu field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetGpu() GpuBenchmarkGpu {
	if o == nil || o.Gpu == nil {
		var ret GpuBenchmarkGpu
		return ret
	}
	return *o.Gpu
}

// GetGpuOk returns a tuple with the Gpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetGpuOk() (*GpuBenchmarkGpu, bool) {
	if o == nil || o.Gpu == nil {
		return nil, false
	}
	return o.Gpu, true
}

// HasGpu returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasGpu() bool {
	return o != nil && o.Gpu != nil
}

// SetGpu gets a reference to the given GpuBenchmarkGpu and assigns it to the Gpu field.
func (o *GpuBenchmarkRunAttributes) SetGpu(v GpuBenchmarkGpu) {
	o.Gpu = &v
}

// GetImportedAt returns the ImportedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetImportedAt() time.Time {
	if o == nil || o.ImportedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ImportedAt
}

// GetImportedAtOk returns a tuple with the ImportedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetImportedAtOk() (*time.Time, bool) {
	if o == nil || o.ImportedAt == nil {
		return nil, false
	}
	return o.ImportedAt, true
}

// HasImportedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasImportedAt() bool {
	return o != nil && o.ImportedAt != nil
}

// SetImportedAt gets a reference to the given time.Time and assigns it to the ImportedAt field.
func (o *GpuBenchmarkRunAttributes) SetImportedAt(v time.Time) {
	o.ImportedAt = &v
}

// GetLocation returns the Location field value.
func (o *GpuBenchmarkRunAttributes) GetLocation() GpuBenchmarkLocation {
	if o == nil {
		var ret GpuBenchmarkLocation
		return ret
	}
	return o.Location
}

// GetLocationOk returns a tuple with the Location field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetLocationOk() (*GpuBenchmarkLocation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Location, true
}

// SetLocation sets field value.
func (o *GpuBenchmarkRunAttributes) SetLocation(v GpuBenchmarkLocation) {
	o.Location = v
}

// GetMaxDurationSeconds returns the MaxDurationSeconds field value.
func (o *GpuBenchmarkRunAttributes) GetMaxDurationSeconds() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxDurationSeconds
}

// GetMaxDurationSecondsOk returns a tuple with the MaxDurationSeconds field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetMaxDurationSecondsOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxDurationSeconds, true
}

// SetMaxDurationSeconds sets field value.
func (o *GpuBenchmarkRunAttributes) SetMaxDurationSeconds(v int64) {
	o.MaxDurationSeconds = v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetReason() string {
	if o == nil || o.Reason == nil {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetReasonOk() (*string, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given string and assigns it to the Reason field.
func (o *GpuBenchmarkRunAttributes) SetReason(v string) {
	o.Reason = &v
}

// GetSource returns the Source field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetSource() GpuBenchmarkRunSource {
	if o == nil || o.Source == nil {
		var ret GpuBenchmarkRunSource
		return ret
	}
	return *o.Source
}

// GetSourceOk returns a tuple with the Source field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetSourceOk() (*GpuBenchmarkRunSource, bool) {
	if o == nil || o.Source == nil {
		return nil, false
	}
	return o.Source, true
}

// HasSource returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasSource() bool {
	return o != nil && o.Source != nil
}

// SetSource gets a reference to the given GpuBenchmarkRunSource and assigns it to the Source field.
func (o *GpuBenchmarkRunAttributes) SetSource(v GpuBenchmarkRunSource) {
	o.Source = &v
}

// GetStatus returns the Status field value.
func (o *GpuBenchmarkRunAttributes) GetStatus() GpuBenchmarkRunStatus {
	if o == nil {
		var ret GpuBenchmarkRunStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetStatusOk() (*GpuBenchmarkRunStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *GpuBenchmarkRunAttributes) SetStatus(v GpuBenchmarkRunStatus) {
	o.Status = v
}

// GetSummary returns the Summary field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetSummary() GpuBenchmarkRunSummary {
	if o == nil || o.Summary == nil {
		var ret GpuBenchmarkRunSummary
		return ret
	}
	return *o.Summary
}

// GetSummaryOk returns a tuple with the Summary field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetSummaryOk() (*GpuBenchmarkRunSummary, bool) {
	if o == nil || o.Summary == nil {
		return nil, false
	}
	return o.Summary, true
}

// HasSummary returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasSummary() bool {
	return o != nil && o.Summary != nil
}

// SetSummary gets a reference to the given GpuBenchmarkRunSummary and assigns it to the Summary field.
func (o *GpuBenchmarkRunAttributes) SetSummary(v GpuBenchmarkRunSummary) {
	o.Summary = &v
}

// GetSweepId returns the SweepId field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetSweepId() uuid.UUID {
	if o == nil || o.SweepId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.SweepId
}

// GetSweepIdOk returns a tuple with the SweepId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetSweepIdOk() (*uuid.UUID, bool) {
	if o == nil || o.SweepId == nil {
		return nil, false
	}
	return o.SweepId, true
}

// HasSweepId returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasSweepId() bool {
	return o != nil && o.SweepId != nil
}

// SetSweepId gets a reference to the given uuid.UUID and assigns it to the SweepId field.
func (o *GpuBenchmarkRunAttributes) SetSweepId(v uuid.UUID) {
	o.SweepId = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *GpuBenchmarkRunAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTargets returns the Targets field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetTargets() GpuBenchmarkTargets {
	if o == nil || o.Targets == nil {
		var ret GpuBenchmarkTargets
		return ret
	}
	return *o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetTargetsOk() (*GpuBenchmarkTargets, bool) {
	if o == nil || o.Targets == nil {
		return nil, false
	}
	return o.Targets, true
}

// HasTargets returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasTargets() bool {
	return o != nil && o.Targets != nil
}

// SetTargets gets a reference to the given GpuBenchmarkTargets and assigns it to the Targets field.
func (o *GpuBenchmarkRunAttributes) SetTargets(v GpuBenchmarkTargets) {
	o.Targets = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *GpuBenchmarkRunAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *GpuBenchmarkRunAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetVerdict returns the Verdict field value if set, zero value otherwise.
func (o *GpuBenchmarkRunAttributes) GetVerdict() GpuBenchmarkRunVerdict {
	if o == nil || o.Verdict == nil {
		var ret GpuBenchmarkRunVerdict
		return ret
	}
	return *o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetVerdictOk() (*GpuBenchmarkRunVerdict, bool) {
	if o == nil || o.Verdict == nil {
		return nil, false
	}
	return o.Verdict, true
}

// HasVerdict returns a boolean if a field has been set.
func (o *GpuBenchmarkRunAttributes) HasVerdict() bool {
	return o != nil && o.Verdict != nil
}

// SetVerdict gets a reference to the given GpuBenchmarkRunVerdict and assigns it to the Verdict field.
func (o *GpuBenchmarkRunAttributes) SetVerdict(v GpuBenchmarkRunVerdict) {
	o.Verdict = &v
}

// GetWorkload returns the Workload field value.
func (o *GpuBenchmarkRunAttributes) GetWorkload() GpuBenchmarkWorkload {
	if o == nil {
		var ret GpuBenchmarkWorkload
		return ret
	}
	return o.Workload
}

// GetWorkloadOk returns a tuple with the Workload field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunAttributes) GetWorkloadOk() (*GpuBenchmarkWorkload, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Workload, true
}

// SetWorkload sets field value.
func (o *GpuBenchmarkRunAttributes) SetWorkload(v GpuBenchmarkWorkload) {
	o.Workload = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkRunAttributes) MarshalJSON() ([]byte, error) {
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
	if o.Cost != nil {
		toSerialize["cost"] = o.Cost
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["definition_version"] = o.DefinitionVersion
	if o.Deployment != nil {
		toSerialize["deployment"] = o.Deployment
	}
	if o.DeploymentConfig != nil {
		toSerialize["deployment_config"] = o.DeploymentConfig
	}
	toSerialize["endpoint"] = o.Endpoint
	if o.FinishedAt != nil {
		if o.FinishedAt.Nanosecond() == 0 {
			toSerialize["finished_at"] = o.FinishedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["finished_at"] = o.FinishedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Gpu != nil {
		toSerialize["gpu"] = o.Gpu
	}
	if o.ImportedAt != nil {
		if o.ImportedAt.Nanosecond() == 0 {
			toSerialize["imported_at"] = o.ImportedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["imported_at"] = o.ImportedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["location"] = o.Location
	toSerialize["max_duration_seconds"] = o.MaxDurationSeconds
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	if o.Source != nil {
		toSerialize["source"] = o.Source
	}
	toSerialize["status"] = o.Status
	if o.Summary != nil {
		toSerialize["summary"] = o.Summary
	}
	if o.SweepId != nil {
		toSerialize["sweep_id"] = o.SweepId
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Targets != nil {
		toSerialize["targets"] = o.Targets
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.Verdict != nil {
		toSerialize["verdict"] = o.Verdict
	}
	toSerialize["workload"] = o.Workload

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkRunAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BenchmarkId        *uuid.UUID                    `json:"benchmark_id"`
		CancelRequestedAt  *time.Time                    `json:"cancel_requested_at,omitempty"`
		Cost               *GpuBenchmarkCost             `json:"cost,omitempty"`
		CreatedAt          *time.Time                    `json:"created_at"`
		CreatedBy          *string                       `json:"created_by"`
		DefinitionVersion  *int64                        `json:"definition_version"`
		Deployment         *GpuBenchmarkDeployment       `json:"deployment,omitempty"`
		DeploymentConfig   *GpuBenchmarkDeploymentConfig `json:"deployment_config,omitempty"`
		Endpoint           *GpuBenchmarkEndpoint         `json:"endpoint"`
		FinishedAt         *time.Time                    `json:"finished_at,omitempty"`
		Gpu                *GpuBenchmarkGpu              `json:"gpu,omitempty"`
		ImportedAt         *time.Time                    `json:"imported_at,omitempty"`
		Location           *GpuBenchmarkLocation         `json:"location"`
		MaxDurationSeconds *int64                        `json:"max_duration_seconds"`
		Reason             *string                       `json:"reason,omitempty"`
		Source             *GpuBenchmarkRunSource        `json:"source,omitempty"`
		Status             *GpuBenchmarkRunStatus        `json:"status"`
		Summary            *GpuBenchmarkRunSummary       `json:"summary,omitempty"`
		SweepId            *uuid.UUID                    `json:"sweep_id,omitempty"`
		Tags               []string                      `json:"tags,omitempty"`
		Targets            *GpuBenchmarkTargets          `json:"targets,omitempty"`
		UpdatedAt          *time.Time                    `json:"updated_at"`
		Verdict            *GpuBenchmarkRunVerdict       `json:"verdict,omitempty"`
		Workload           *GpuBenchmarkWorkload         `json:"workload"`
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
	if all.Endpoint == nil {
		return fmt.Errorf("required field endpoint missing")
	}
	if all.Location == nil {
		return fmt.Errorf("required field location missing")
	}
	if all.MaxDurationSeconds == nil {
		return fmt.Errorf("required field max_duration_seconds missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	if all.Workload == nil {
		return fmt.Errorf("required field workload missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"benchmark_id", "cancel_requested_at", "cost", "created_at", "created_by", "definition_version", "deployment", "deployment_config", "endpoint", "finished_at", "gpu", "imported_at", "location", "max_duration_seconds", "reason", "source", "status", "summary", "sweep_id", "tags", "targets", "updated_at", "verdict", "workload"})
	} else {
		return err
	}

	hasInvalidField := false
	o.BenchmarkId = *all.BenchmarkId
	o.CancelRequestedAt = all.CancelRequestedAt
	if all.Cost != nil && all.Cost.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Cost = all.Cost
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.DefinitionVersion = *all.DefinitionVersion
	if all.Deployment != nil && all.Deployment.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Deployment = all.Deployment
	if all.DeploymentConfig != nil && all.DeploymentConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.DeploymentConfig = all.DeploymentConfig
	if all.Endpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Endpoint = *all.Endpoint
	o.FinishedAt = all.FinishedAt
	if all.Gpu != nil && all.Gpu.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Gpu = all.Gpu
	o.ImportedAt = all.ImportedAt
	if all.Location.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Location = *all.Location
	o.MaxDurationSeconds = *all.MaxDurationSeconds
	o.Reason = all.Reason
	if all.Source != nil && !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = all.Source
	}
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	if all.Summary != nil && all.Summary.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Summary = all.Summary
	o.SweepId = all.SweepId
	o.Tags = all.Tags
	if all.Targets != nil && all.Targets.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Targets = all.Targets
	o.UpdatedAt = *all.UpdatedAt
	if all.Verdict != nil && all.Verdict.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Verdict = all.Verdict
	if all.Workload.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Workload = *all.Workload

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
