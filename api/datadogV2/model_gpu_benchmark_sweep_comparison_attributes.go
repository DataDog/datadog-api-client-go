// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepComparisonAttributes A sweep compared step by step, matching steps by concurrency.
type GpuBenchmarkSweepComparisonAttributes struct {
	// One comparison per completed step that has a run to compare with.
	Steps []GpuBenchmarkSweepComparisonStep `json:"steps"`
	// The sweep compared with, when one was requested.
	WithSweepId *uuid.UUID `json:"with_sweep_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSweepComparisonAttributes instantiates a new GpuBenchmarkSweepComparisonAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSweepComparisonAttributes(steps []GpuBenchmarkSweepComparisonStep) *GpuBenchmarkSweepComparisonAttributes {
	this := GpuBenchmarkSweepComparisonAttributes{}
	this.Steps = steps
	return &this
}

// NewGpuBenchmarkSweepComparisonAttributesWithDefaults instantiates a new GpuBenchmarkSweepComparisonAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSweepComparisonAttributesWithDefaults() *GpuBenchmarkSweepComparisonAttributes {
	this := GpuBenchmarkSweepComparisonAttributes{}
	return &this
}

// GetSteps returns the Steps field value.
func (o *GpuBenchmarkSweepComparisonAttributes) GetSteps() []GpuBenchmarkSweepComparisonStep {
	if o == nil {
		var ret []GpuBenchmarkSweepComparisonStep
		return ret
	}
	return o.Steps
}

// GetStepsOk returns a tuple with the Steps field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonAttributes) GetStepsOk() (*[]GpuBenchmarkSweepComparisonStep, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Steps, true
}

// SetSteps sets field value.
func (o *GpuBenchmarkSweepComparisonAttributes) SetSteps(v []GpuBenchmarkSweepComparisonStep) {
	o.Steps = v
}

// GetWithSweepId returns the WithSweepId field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepComparisonAttributes) GetWithSweepId() uuid.UUID {
	if o == nil || o.WithSweepId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.WithSweepId
}

// GetWithSweepIdOk returns a tuple with the WithSweepId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonAttributes) GetWithSweepIdOk() (*uuid.UUID, bool) {
	if o == nil || o.WithSweepId == nil {
		return nil, false
	}
	return o.WithSweepId, true
}

// HasWithSweepId returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepComparisonAttributes) HasWithSweepId() bool {
	return o != nil && o.WithSweepId != nil
}

// SetWithSweepId gets a reference to the given uuid.UUID and assigns it to the WithSweepId field.
func (o *GpuBenchmarkSweepComparisonAttributes) SetWithSweepId(v uuid.UUID) {
	o.WithSweepId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSweepComparisonAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["steps"] = o.Steps
	if o.WithSweepId != nil {
		toSerialize["with_sweep_id"] = o.WithSweepId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSweepComparisonAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Steps       *[]GpuBenchmarkSweepComparisonStep `json:"steps"`
		WithSweepId *uuid.UUID                         `json:"with_sweep_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Steps == nil {
		return fmt.Errorf("required field steps missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"steps", "with_sweep_id"})
	} else {
		return err
	}
	o.Steps = *all.Steps
	o.WithSweepId = all.WithSweepId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
