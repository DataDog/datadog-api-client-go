// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkTargets Latency targets. A request within all of them counts as a good request. Zero or omitted means no target.
type GpuBenchmarkTargets struct {
	// Target inter-token latency (time per output token), in milliseconds.
	ItlMs *float64 `json:"itl_ms,omitempty"`
	// Target time to first token, in milliseconds.
	TtftMs *float64 `json:"ttft_ms,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkTargets instantiates a new GpuBenchmarkTargets object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkTargets() *GpuBenchmarkTargets {
	this := GpuBenchmarkTargets{}
	return &this
}

// NewGpuBenchmarkTargetsWithDefaults instantiates a new GpuBenchmarkTargets object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkTargetsWithDefaults() *GpuBenchmarkTargets {
	this := GpuBenchmarkTargets{}
	return &this
}

// GetItlMs returns the ItlMs field value if set, zero value otherwise.
func (o *GpuBenchmarkTargets) GetItlMs() float64 {
	if o == nil || o.ItlMs == nil {
		var ret float64
		return ret
	}
	return *o.ItlMs
}

// GetItlMsOk returns a tuple with the ItlMs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkTargets) GetItlMsOk() (*float64, bool) {
	if o == nil || o.ItlMs == nil {
		return nil, false
	}
	return o.ItlMs, true
}

// HasItlMs returns a boolean if a field has been set.
func (o *GpuBenchmarkTargets) HasItlMs() bool {
	return o != nil && o.ItlMs != nil
}

// SetItlMs gets a reference to the given float64 and assigns it to the ItlMs field.
func (o *GpuBenchmarkTargets) SetItlMs(v float64) {
	o.ItlMs = &v
}

// GetTtftMs returns the TtftMs field value if set, zero value otherwise.
func (o *GpuBenchmarkTargets) GetTtftMs() float64 {
	if o == nil || o.TtftMs == nil {
		var ret float64
		return ret
	}
	return *o.TtftMs
}

// GetTtftMsOk returns a tuple with the TtftMs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkTargets) GetTtftMsOk() (*float64, bool) {
	if o == nil || o.TtftMs == nil {
		return nil, false
	}
	return o.TtftMs, true
}

// HasTtftMs returns a boolean if a field has been set.
func (o *GpuBenchmarkTargets) HasTtftMs() bool {
	return o != nil && o.TtftMs != nil
}

// SetTtftMs gets a reference to the given float64 and assigns it to the TtftMs field.
func (o *GpuBenchmarkTargets) SetTtftMs(v float64) {
	o.TtftMs = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkTargets) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ItlMs != nil {
		toSerialize["itl_ms"] = o.ItlMs
	}
	if o.TtftMs != nil {
		toSerialize["ttft_ms"] = o.TtftMs
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkTargets) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ItlMs  *float64 `json:"itl_ms,omitempty"`
		TtftMs *float64 `json:"ttft_ms,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"itl_ms", "ttft_ms"})
	} else {
		return err
	}
	o.ItlMs = all.ItlMs
	o.TtftMs = all.TtftMs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
