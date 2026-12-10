// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkCreateAttributes Attributes of a GPU benchmark to create.
type GpuBenchmarkCreateAttributes struct {
	// The model deployment behind the endpoint, as GPU Monitoring identifies it. Runs record it, so runs of different benchmarks can be compared by deployment. Not part of the run definition.
	Deployment *GpuBenchmarkDeployment `json:"deployment,omitempty"`
	// The OpenAI-compatible chat completions endpoint to benchmark.
	Endpoint GpuBenchmarkEndpointInput `json:"endpoint"`
	// The GPUs behind the endpoint, as the benchmark declares them, for endpoints whose
	// deployment configuration GPU Monitoring can't read, such as a hosted API. Sweep steps
	// count GPUs from `count` when a run has no captured configuration, and runs are tagged
	// `gpu_type` with `type`. Not part of the run definition. On update, it replaces the
	// declared GPUs as a whole, and `{}` clears them.
	Gpu *GpuBenchmarkGpu `json:"gpu,omitempty"`
	// Where runs execute. Part of the run definition.
	Location *GpuBenchmarkLocation `json:"location,omitempty"`
	// A run that lasts longer is stopped: 60 to 86400 seconds (24 hours), or for a scenario, at least its duration plus 3600 seconds of setup. Defaults to 600, or to a scenario's minimum.
	MaxDurationSeconds *int64 `json:"max_duration_seconds,omitempty"`
	// Name of the benchmark.
	Name string `json:"name"`
	// Sets the benchmark's schedule, as the caller. On update, it replaces the schedule as a
	// whole, and `{}` removes it.
	Schedule *GpuBenchmarkScheduleInput `json:"schedule,omitempty"`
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
	// The traffic of a run: synthetic prompts, a scenario, or the organization's own dataset. Part of the run definition. On update, it replaces the stored workload as a whole.
	Workload *GpuBenchmarkWorkload `json:"workload,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkCreateAttributes instantiates a new GpuBenchmarkCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkCreateAttributes(endpoint GpuBenchmarkEndpointInput, name string) *GpuBenchmarkCreateAttributes {
	this := GpuBenchmarkCreateAttributes{}
	this.Endpoint = endpoint
	this.Name = name
	return &this
}

// NewGpuBenchmarkCreateAttributesWithDefaults instantiates a new GpuBenchmarkCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkCreateAttributesWithDefaults() *GpuBenchmarkCreateAttributes {
	this := GpuBenchmarkCreateAttributes{}
	return &this
}

// GetDeployment returns the Deployment field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetDeployment() GpuBenchmarkDeployment {
	if o == nil || o.Deployment == nil {
		var ret GpuBenchmarkDeployment
		return ret
	}
	return *o.Deployment
}

// GetDeploymentOk returns a tuple with the Deployment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetDeploymentOk() (*GpuBenchmarkDeployment, bool) {
	if o == nil || o.Deployment == nil {
		return nil, false
	}
	return o.Deployment, true
}

// HasDeployment returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasDeployment() bool {
	return o != nil && o.Deployment != nil
}

// SetDeployment gets a reference to the given GpuBenchmarkDeployment and assigns it to the Deployment field.
func (o *GpuBenchmarkCreateAttributes) SetDeployment(v GpuBenchmarkDeployment) {
	o.Deployment = &v
}

// GetEndpoint returns the Endpoint field value.
func (o *GpuBenchmarkCreateAttributes) GetEndpoint() GpuBenchmarkEndpointInput {
	if o == nil {
		var ret GpuBenchmarkEndpointInput
		return ret
	}
	return o.Endpoint
}

// GetEndpointOk returns a tuple with the Endpoint field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetEndpointOk() (*GpuBenchmarkEndpointInput, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Endpoint, true
}

// SetEndpoint sets field value.
func (o *GpuBenchmarkCreateAttributes) SetEndpoint(v GpuBenchmarkEndpointInput) {
	o.Endpoint = v
}

// GetGpu returns the Gpu field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetGpu() GpuBenchmarkGpu {
	if o == nil || o.Gpu == nil {
		var ret GpuBenchmarkGpu
		return ret
	}
	return *o.Gpu
}

// GetGpuOk returns a tuple with the Gpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetGpuOk() (*GpuBenchmarkGpu, bool) {
	if o == nil || o.Gpu == nil {
		return nil, false
	}
	return o.Gpu, true
}

// HasGpu returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasGpu() bool {
	return o != nil && o.Gpu != nil
}

// SetGpu gets a reference to the given GpuBenchmarkGpu and assigns it to the Gpu field.
func (o *GpuBenchmarkCreateAttributes) SetGpu(v GpuBenchmarkGpu) {
	o.Gpu = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetLocation() GpuBenchmarkLocation {
	if o == nil || o.Location == nil {
		var ret GpuBenchmarkLocation
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetLocationOk() (*GpuBenchmarkLocation, bool) {
	if o == nil || o.Location == nil {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasLocation() bool {
	return o != nil && o.Location != nil
}

// SetLocation gets a reference to the given GpuBenchmarkLocation and assigns it to the Location field.
func (o *GpuBenchmarkCreateAttributes) SetLocation(v GpuBenchmarkLocation) {
	o.Location = &v
}

// GetMaxDurationSeconds returns the MaxDurationSeconds field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetMaxDurationSeconds() int64 {
	if o == nil || o.MaxDurationSeconds == nil {
		var ret int64
		return ret
	}
	return *o.MaxDurationSeconds
}

// GetMaxDurationSecondsOk returns a tuple with the MaxDurationSeconds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetMaxDurationSecondsOk() (*int64, bool) {
	if o == nil || o.MaxDurationSeconds == nil {
		return nil, false
	}
	return o.MaxDurationSeconds, true
}

// HasMaxDurationSeconds returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasMaxDurationSeconds() bool {
	return o != nil && o.MaxDurationSeconds != nil
}

// SetMaxDurationSeconds gets a reference to the given int64 and assigns it to the MaxDurationSeconds field.
func (o *GpuBenchmarkCreateAttributes) SetMaxDurationSeconds(v int64) {
	o.MaxDurationSeconds = &v
}

// GetName returns the Name field value.
func (o *GpuBenchmarkCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetSchedule() GpuBenchmarkScheduleInput {
	if o == nil || o.Schedule == nil {
		var ret GpuBenchmarkScheduleInput
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetScheduleOk() (*GpuBenchmarkScheduleInput, bool) {
	if o == nil || o.Schedule == nil {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasSchedule() bool {
	return o != nil && o.Schedule != nil
}

// SetSchedule gets a reference to the given GpuBenchmarkScheduleInput and assigns it to the Schedule field.
func (o *GpuBenchmarkCreateAttributes) SetSchedule(v GpuBenchmarkScheduleInput) {
	o.Schedule = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *GpuBenchmarkCreateAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTargets returns the Targets field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetTargets() GpuBenchmarkTargets {
	if o == nil || o.Targets == nil {
		var ret GpuBenchmarkTargets
		return ret
	}
	return *o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetTargetsOk() (*GpuBenchmarkTargets, bool) {
	if o == nil || o.Targets == nil {
		return nil, false
	}
	return o.Targets, true
}

// HasTargets returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasTargets() bool {
	return o != nil && o.Targets != nil
}

// SetTargets gets a reference to the given GpuBenchmarkTargets and assigns it to the Targets field.
func (o *GpuBenchmarkCreateAttributes) SetTargets(v GpuBenchmarkTargets) {
	o.Targets = &v
}

// GetWorkload returns the Workload field value if set, zero value otherwise.
func (o *GpuBenchmarkCreateAttributes) GetWorkload() GpuBenchmarkWorkload {
	if o == nil || o.Workload == nil {
		var ret GpuBenchmarkWorkload
		return ret
	}
	return *o.Workload
}

// GetWorkloadOk returns a tuple with the Workload field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCreateAttributes) GetWorkloadOk() (*GpuBenchmarkWorkload, bool) {
	if o == nil || o.Workload == nil {
		return nil, false
	}
	return o.Workload, true
}

// HasWorkload returns a boolean if a field has been set.
func (o *GpuBenchmarkCreateAttributes) HasWorkload() bool {
	return o != nil && o.Workload != nil
}

// SetWorkload gets a reference to the given GpuBenchmarkWorkload and assigns it to the Workload field.
func (o *GpuBenchmarkCreateAttributes) SetWorkload(v GpuBenchmarkWorkload) {
	o.Workload = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Deployment != nil {
		toSerialize["deployment"] = o.Deployment
	}
	toSerialize["endpoint"] = o.Endpoint
	if o.Gpu != nil {
		toSerialize["gpu"] = o.Gpu
	}
	if o.Location != nil {
		toSerialize["location"] = o.Location
	}
	if o.MaxDurationSeconds != nil {
		toSerialize["max_duration_seconds"] = o.MaxDurationSeconds
	}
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
	if o.Workload != nil {
		toSerialize["workload"] = o.Workload
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Deployment         *GpuBenchmarkDeployment    `json:"deployment,omitempty"`
		Endpoint           *GpuBenchmarkEndpointInput `json:"endpoint"`
		Gpu                *GpuBenchmarkGpu           `json:"gpu,omitempty"`
		Location           *GpuBenchmarkLocation      `json:"location,omitempty"`
		MaxDurationSeconds *int64                     `json:"max_duration_seconds,omitempty"`
		Name               *string                    `json:"name"`
		Schedule           *GpuBenchmarkScheduleInput `json:"schedule,omitempty"`
		Tags               []string                   `json:"tags,omitempty"`
		Targets            *GpuBenchmarkTargets       `json:"targets,omitempty"`
		Workload           *GpuBenchmarkWorkload      `json:"workload,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Endpoint == nil {
		return fmt.Errorf("required field endpoint missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"deployment", "endpoint", "gpu", "location", "max_duration_seconds", "name", "schedule", "tags", "targets", "workload"})
	} else {
		return err
	}

	hasInvalidField := false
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
	if all.Location != nil && all.Location.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Location = all.Location
	o.MaxDurationSeconds = all.MaxDurationSeconds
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
	if all.Workload != nil && all.Workload.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Workload = all.Workload

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
