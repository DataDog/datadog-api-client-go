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

// GpuBenchmarkAttributes Attributes of a GPU benchmark.
type GpuBenchmarkAttributes struct {
	// The run this benchmark's runs are compared with by default: a completed run of the organization, possibly of another benchmark. Not part of the run definition.
	BaselineRunId *uuid.UUID `json:"baseline_run_id,omitempty"`
	// Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the user who created the benchmark.
	CreatedBy string `json:"created_by"`
	// Version of the run definition: the endpoint, the location and the workload. It increments when one of them changes.
	DefinitionVersion int64 `json:"definition_version"`
	// The model deployment behind the endpoint, as GPU Monitoring identifies it. Runs record it, so runs of different benchmarks can be compared by deployment. Not part of the run definition.
	Deployment *GpuBenchmarkDeployment `json:"deployment,omitempty"`
	// The OpenAI-compatible chat completions endpoint under test.
	Endpoint GpuBenchmarkEndpoint `json:"endpoint"`
	// The GPUs behind the endpoint, as the benchmark declares them, for endpoints whose
	// deployment configuration GPU Monitoring can't read, such as a hosted API. Sweep steps
	// count GPUs from `count` when a run has no captured configuration, and runs are tagged
	// `gpu_type` with `type`. Not part of the run definition. On update, it replaces the
	// declared GPUs as a whole, and `{}` clears them.
	Gpu *GpuBenchmarkGpu `json:"gpu,omitempty"`
	// Where runs execute. Part of the run definition.
	Location GpuBenchmarkLocation `json:"location"`
	// A run that lasts longer is stopped. Not part of the run definition.
	MaxDurationSeconds int64 `json:"max_duration_seconds"`
	// Name of the benchmark.
	Name string `json:"name"`
	// Starts a run of the benchmark on a cron, evaluated in UTC, at most once an hour. Runs
	// start within a few minutes of each firing, as the user who last set the schedule, and a
	// firing is skipped while the benchmark already has an active run or sweep. Not part of
	// the run definition.
	Schedule *GpuBenchmarkSchedule `json:"schedule,omitempty"`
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
	// The traffic of a run: synthetic prompts, a scenario, or the organization's own dataset. Part of the run definition. On update, it replaces the stored workload as a whole.
	Workload GpuBenchmarkWorkload `json:"workload"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkAttributes instantiates a new GpuBenchmarkAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkAttributes(createdAt time.Time, createdBy string, definitionVersion int64, endpoint GpuBenchmarkEndpoint, location GpuBenchmarkLocation, maxDurationSeconds int64, name string, updatedAt time.Time, workload GpuBenchmarkWorkload) *GpuBenchmarkAttributes {
	this := GpuBenchmarkAttributes{}
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.DefinitionVersion = definitionVersion
	this.Endpoint = endpoint
	this.Location = location
	this.MaxDurationSeconds = maxDurationSeconds
	this.Name = name
	this.UpdatedAt = updatedAt
	this.Workload = workload
	return &this
}

// NewGpuBenchmarkAttributesWithDefaults instantiates a new GpuBenchmarkAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkAttributesWithDefaults() *GpuBenchmarkAttributes {
	this := GpuBenchmarkAttributes{}
	return &this
}

// GetBaselineRunId returns the BaselineRunId field value if set, zero value otherwise.
func (o *GpuBenchmarkAttributes) GetBaselineRunId() uuid.UUID {
	if o == nil || o.BaselineRunId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.BaselineRunId
}

// GetBaselineRunIdOk returns a tuple with the BaselineRunId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetBaselineRunIdOk() (*uuid.UUID, bool) {
	if o == nil || o.BaselineRunId == nil {
		return nil, false
	}
	return o.BaselineRunId, true
}

// HasBaselineRunId returns a boolean if a field has been set.
func (o *GpuBenchmarkAttributes) HasBaselineRunId() bool {
	return o != nil && o.BaselineRunId != nil
}

// SetBaselineRunId gets a reference to the given uuid.UUID and assigns it to the BaselineRunId field.
func (o *GpuBenchmarkAttributes) SetBaselineRunId(v uuid.UUID) {
	o.BaselineRunId = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *GpuBenchmarkAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *GpuBenchmarkAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *GpuBenchmarkAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *GpuBenchmarkAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetDefinitionVersion returns the DefinitionVersion field value.
func (o *GpuBenchmarkAttributes) GetDefinitionVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DefinitionVersion
}

// GetDefinitionVersionOk returns a tuple with the DefinitionVersion field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetDefinitionVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DefinitionVersion, true
}

// SetDefinitionVersion sets field value.
func (o *GpuBenchmarkAttributes) SetDefinitionVersion(v int64) {
	o.DefinitionVersion = v
}

// GetDeployment returns the Deployment field value if set, zero value otherwise.
func (o *GpuBenchmarkAttributes) GetDeployment() GpuBenchmarkDeployment {
	if o == nil || o.Deployment == nil {
		var ret GpuBenchmarkDeployment
		return ret
	}
	return *o.Deployment
}

// GetDeploymentOk returns a tuple with the Deployment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetDeploymentOk() (*GpuBenchmarkDeployment, bool) {
	if o == nil || o.Deployment == nil {
		return nil, false
	}
	return o.Deployment, true
}

// HasDeployment returns a boolean if a field has been set.
func (o *GpuBenchmarkAttributes) HasDeployment() bool {
	return o != nil && o.Deployment != nil
}

// SetDeployment gets a reference to the given GpuBenchmarkDeployment and assigns it to the Deployment field.
func (o *GpuBenchmarkAttributes) SetDeployment(v GpuBenchmarkDeployment) {
	o.Deployment = &v
}

// GetEndpoint returns the Endpoint field value.
func (o *GpuBenchmarkAttributes) GetEndpoint() GpuBenchmarkEndpoint {
	if o == nil {
		var ret GpuBenchmarkEndpoint
		return ret
	}
	return o.Endpoint
}

// GetEndpointOk returns a tuple with the Endpoint field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetEndpointOk() (*GpuBenchmarkEndpoint, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Endpoint, true
}

// SetEndpoint sets field value.
func (o *GpuBenchmarkAttributes) SetEndpoint(v GpuBenchmarkEndpoint) {
	o.Endpoint = v
}

// GetGpu returns the Gpu field value if set, zero value otherwise.
func (o *GpuBenchmarkAttributes) GetGpu() GpuBenchmarkGpu {
	if o == nil || o.Gpu == nil {
		var ret GpuBenchmarkGpu
		return ret
	}
	return *o.Gpu
}

// GetGpuOk returns a tuple with the Gpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetGpuOk() (*GpuBenchmarkGpu, bool) {
	if o == nil || o.Gpu == nil {
		return nil, false
	}
	return o.Gpu, true
}

// HasGpu returns a boolean if a field has been set.
func (o *GpuBenchmarkAttributes) HasGpu() bool {
	return o != nil && o.Gpu != nil
}

// SetGpu gets a reference to the given GpuBenchmarkGpu and assigns it to the Gpu field.
func (o *GpuBenchmarkAttributes) SetGpu(v GpuBenchmarkGpu) {
	o.Gpu = &v
}

// GetLocation returns the Location field value.
func (o *GpuBenchmarkAttributes) GetLocation() GpuBenchmarkLocation {
	if o == nil {
		var ret GpuBenchmarkLocation
		return ret
	}
	return o.Location
}

// GetLocationOk returns a tuple with the Location field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetLocationOk() (*GpuBenchmarkLocation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Location, true
}

// SetLocation sets field value.
func (o *GpuBenchmarkAttributes) SetLocation(v GpuBenchmarkLocation) {
	o.Location = v
}

// GetMaxDurationSeconds returns the MaxDurationSeconds field value.
func (o *GpuBenchmarkAttributes) GetMaxDurationSeconds() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxDurationSeconds
}

// GetMaxDurationSecondsOk returns a tuple with the MaxDurationSeconds field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetMaxDurationSecondsOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxDurationSeconds, true
}

// SetMaxDurationSeconds sets field value.
func (o *GpuBenchmarkAttributes) SetMaxDurationSeconds(v int64) {
	o.MaxDurationSeconds = v
}

// GetName returns the Name field value.
func (o *GpuBenchmarkAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkAttributes) SetName(v string) {
	o.Name = v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *GpuBenchmarkAttributes) GetSchedule() GpuBenchmarkSchedule {
	if o == nil || o.Schedule == nil {
		var ret GpuBenchmarkSchedule
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetScheduleOk() (*GpuBenchmarkSchedule, bool) {
	if o == nil || o.Schedule == nil {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *GpuBenchmarkAttributes) HasSchedule() bool {
	return o != nil && o.Schedule != nil
}

// SetSchedule gets a reference to the given GpuBenchmarkSchedule and assigns it to the Schedule field.
func (o *GpuBenchmarkAttributes) SetSchedule(v GpuBenchmarkSchedule) {
	o.Schedule = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *GpuBenchmarkAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *GpuBenchmarkAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *GpuBenchmarkAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTargets returns the Targets field value if set, zero value otherwise.
func (o *GpuBenchmarkAttributes) GetTargets() GpuBenchmarkTargets {
	if o == nil || o.Targets == nil {
		var ret GpuBenchmarkTargets
		return ret
	}
	return *o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetTargetsOk() (*GpuBenchmarkTargets, bool) {
	if o == nil || o.Targets == nil {
		return nil, false
	}
	return o.Targets, true
}

// HasTargets returns a boolean if a field has been set.
func (o *GpuBenchmarkAttributes) HasTargets() bool {
	return o != nil && o.Targets != nil
}

// SetTargets gets a reference to the given GpuBenchmarkTargets and assigns it to the Targets field.
func (o *GpuBenchmarkAttributes) SetTargets(v GpuBenchmarkTargets) {
	o.Targets = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *GpuBenchmarkAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *GpuBenchmarkAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetWorkload returns the Workload field value.
func (o *GpuBenchmarkAttributes) GetWorkload() GpuBenchmarkWorkload {
	if o == nil {
		var ret GpuBenchmarkWorkload
		return ret
	}
	return o.Workload
}

// GetWorkloadOk returns a tuple with the Workload field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkAttributes) GetWorkloadOk() (*GpuBenchmarkWorkload, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Workload, true
}

// SetWorkload sets field value.
func (o *GpuBenchmarkAttributes) SetWorkload(v GpuBenchmarkWorkload) {
	o.Workload = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.BaselineRunId != nil {
		toSerialize["baseline_run_id"] = o.BaselineRunId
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
	toSerialize["endpoint"] = o.Endpoint
	if o.Gpu != nil {
		toSerialize["gpu"] = o.Gpu
	}
	toSerialize["location"] = o.Location
	toSerialize["max_duration_seconds"] = o.MaxDurationSeconds
	toSerialize["name"] = o.Name
	if o.Schedule != nil {
		toSerialize["schedule"] = o.Schedule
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
	toSerialize["workload"] = o.Workload

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BaselineRunId      *uuid.UUID              `json:"baseline_run_id,omitempty"`
		CreatedAt          *time.Time              `json:"created_at"`
		CreatedBy          *string                 `json:"created_by"`
		DefinitionVersion  *int64                  `json:"definition_version"`
		Deployment         *GpuBenchmarkDeployment `json:"deployment,omitempty"`
		Endpoint           *GpuBenchmarkEndpoint   `json:"endpoint"`
		Gpu                *GpuBenchmarkGpu        `json:"gpu,omitempty"`
		Location           *GpuBenchmarkLocation   `json:"location"`
		MaxDurationSeconds *int64                  `json:"max_duration_seconds"`
		Name               *string                 `json:"name"`
		Schedule           *GpuBenchmarkSchedule   `json:"schedule,omitempty"`
		Tags               []string                `json:"tags,omitempty"`
		Targets            *GpuBenchmarkTargets    `json:"targets,omitempty"`
		UpdatedAt          *time.Time              `json:"updated_at"`
		Workload           *GpuBenchmarkWorkload   `json:"workload"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	if all.Workload == nil {
		return fmt.Errorf("required field workload missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"baseline_run_id", "created_at", "created_by", "definition_version", "deployment", "endpoint", "gpu", "location", "max_duration_seconds", "name", "schedule", "tags", "targets", "updated_at", "workload"})
	} else {
		return err
	}

	hasInvalidField := false
	o.BaselineRunId = all.BaselineRunId
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.DefinitionVersion = *all.DefinitionVersion
	if all.Deployment != nil && all.Deployment.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Deployment = all.Deployment
	if all.Endpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Endpoint = *all.Endpoint
	if all.Gpu != nil && all.Gpu.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Gpu = all.Gpu
	if all.Location.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Location = *all.Location
	o.MaxDurationSeconds = *all.MaxDurationSeconds
	o.Name = *all.Name
	if all.Schedule != nil && all.Schedule.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Schedule = all.Schedule
	o.Tags = all.Tags
	if all.Targets != nil && all.Targets.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Targets = all.Targets
	o.UpdatedAt = *all.UpdatedAt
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
