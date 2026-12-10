// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepResult The highest concurrency within the targets.
type GpuBenchmarkSweepResult struct {
	// The highest concurrency within the targets. Omitted when the kind is `none`.
	Concurrency *int64 `json:"concurrency,omitempty"`
	// Outcome of a sweep: `found` (a level above the result failed), `reached_max` (the highest level tried passed, so the result is a lower bound) or `none` (even the lowest level failed).
	Kind GpuBenchmarkSweepResultKind `json:"kind"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSweepResult instantiates a new GpuBenchmarkSweepResult object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSweepResult(kind GpuBenchmarkSweepResultKind) *GpuBenchmarkSweepResult {
	this := GpuBenchmarkSweepResult{}
	this.Kind = kind
	return &this
}

// NewGpuBenchmarkSweepResultWithDefaults instantiates a new GpuBenchmarkSweepResult object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSweepResultWithDefaults() *GpuBenchmarkSweepResult {
	this := GpuBenchmarkSweepResult{}
	return &this
}

// GetConcurrency returns the Concurrency field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepResult) GetConcurrency() int64 {
	if o == nil || o.Concurrency == nil {
		var ret int64
		return ret
	}
	return *o.Concurrency
}

// GetConcurrencyOk returns a tuple with the Concurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepResult) GetConcurrencyOk() (*int64, bool) {
	if o == nil || o.Concurrency == nil {
		return nil, false
	}
	return o.Concurrency, true
}

// HasConcurrency returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepResult) HasConcurrency() bool {
	return o != nil && o.Concurrency != nil
}

// SetConcurrency gets a reference to the given int64 and assigns it to the Concurrency field.
func (o *GpuBenchmarkSweepResult) SetConcurrency(v int64) {
	o.Concurrency = &v
}

// GetKind returns the Kind field value.
func (o *GpuBenchmarkSweepResult) GetKind() GpuBenchmarkSweepResultKind {
	if o == nil {
		var ret GpuBenchmarkSweepResultKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepResult) GetKindOk() (*GpuBenchmarkSweepResultKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *GpuBenchmarkSweepResult) SetKind(v GpuBenchmarkSweepResultKind) {
	o.Kind = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSweepResult) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Concurrency != nil {
		toSerialize["concurrency"] = o.Concurrency
	}
	toSerialize["kind"] = o.Kind

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSweepResult) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Concurrency *int64                       `json:"concurrency,omitempty"`
		Kind        *GpuBenchmarkSweepResultKind `json:"kind"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"concurrency", "kind"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Concurrency = all.Concurrency
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
