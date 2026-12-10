// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkScenario A named AIPerf scenario, which fixes everything but the load.
type GpuBenchmarkScenario struct {
	// Context length of the replayed traces. Use `256k` for endpoints with a context window of about 256k tokens.
	Context *GpuBenchmarkScenarioContext `json:"context,omitempty"`
	// Length of the profiling phase, in seconds.
	DurationSeconds *int64 `json:"duration_seconds,omitempty"`
	// A named AIPerf scenario. `agentx` replays the AgentX traces published by SemiAnalysis: coding agent sessions, with their timing.
	Name GpuBenchmarkScenarioName `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkScenario instantiates a new GpuBenchmarkScenario object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkScenario(name GpuBenchmarkScenarioName) *GpuBenchmarkScenario {
	this := GpuBenchmarkScenario{}
	var context GpuBenchmarkScenarioContext = GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_1M
	this.Context = &context
	var durationSeconds int64 = 1800
	this.DurationSeconds = &durationSeconds
	this.Name = name
	return &this
}

// NewGpuBenchmarkScenarioWithDefaults instantiates a new GpuBenchmarkScenario object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkScenarioWithDefaults() *GpuBenchmarkScenario {
	this := GpuBenchmarkScenario{}
	var context GpuBenchmarkScenarioContext = GPUBENCHMARKSCENARIOCONTEXT_CONTEXT_1M
	this.Context = &context
	var durationSeconds int64 = 1800
	this.DurationSeconds = &durationSeconds
	return &this
}

// GetContext returns the Context field value if set, zero value otherwise.
func (o *GpuBenchmarkScenario) GetContext() GpuBenchmarkScenarioContext {
	if o == nil || o.Context == nil {
		var ret GpuBenchmarkScenarioContext
		return ret
	}
	return *o.Context
}

// GetContextOk returns a tuple with the Context field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkScenario) GetContextOk() (*GpuBenchmarkScenarioContext, bool) {
	if o == nil || o.Context == nil {
		return nil, false
	}
	return o.Context, true
}

// HasContext returns a boolean if a field has been set.
func (o *GpuBenchmarkScenario) HasContext() bool {
	return o != nil && o.Context != nil
}

// SetContext gets a reference to the given GpuBenchmarkScenarioContext and assigns it to the Context field.
func (o *GpuBenchmarkScenario) SetContext(v GpuBenchmarkScenarioContext) {
	o.Context = &v
}

// GetDurationSeconds returns the DurationSeconds field value if set, zero value otherwise.
func (o *GpuBenchmarkScenario) GetDurationSeconds() int64 {
	if o == nil || o.DurationSeconds == nil {
		var ret int64
		return ret
	}
	return *o.DurationSeconds
}

// GetDurationSecondsOk returns a tuple with the DurationSeconds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkScenario) GetDurationSecondsOk() (*int64, bool) {
	if o == nil || o.DurationSeconds == nil {
		return nil, false
	}
	return o.DurationSeconds, true
}

// HasDurationSeconds returns a boolean if a field has been set.
func (o *GpuBenchmarkScenario) HasDurationSeconds() bool {
	return o != nil && o.DurationSeconds != nil
}

// SetDurationSeconds gets a reference to the given int64 and assigns it to the DurationSeconds field.
func (o *GpuBenchmarkScenario) SetDurationSeconds(v int64) {
	o.DurationSeconds = &v
}

// GetName returns the Name field value.
func (o *GpuBenchmarkScenario) GetName() GpuBenchmarkScenarioName {
	if o == nil {
		var ret GpuBenchmarkScenarioName
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkScenario) GetNameOk() (*GpuBenchmarkScenarioName, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkScenario) SetName(v GpuBenchmarkScenarioName) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkScenario) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Context != nil {
		toSerialize["context"] = o.Context
	}
	if o.DurationSeconds != nil {
		toSerialize["duration_seconds"] = o.DurationSeconds
	}
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkScenario) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Context         *GpuBenchmarkScenarioContext `json:"context,omitempty"`
		DurationSeconds *int64                       `json:"duration_seconds,omitempty"`
		Name            *GpuBenchmarkScenarioName    `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"context", "duration_seconds", "name"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Context != nil && !all.Context.IsValid() {
		hasInvalidField = true
	} else {
		o.Context = all.Context
	}
	o.DurationSeconds = all.DurationSeconds
	if !all.Name.IsValid() {
		hasInvalidField = true
	} else {
		o.Name = *all.Name
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
