// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HostMetrics Host Metrics collected.
type HostMetrics struct {
	// The percent of CPU used (everything but idle).
	Cpu datadog.NullableFloat64 `json:"cpu,omitempty"`
	// The percent of CPU spent waiting on the IO (not reported for all platforms).
	Iowait datadog.NullableFloat64 `json:"iowait,omitempty"`
	// The system load over the last 15 minutes.
	Load datadog.NullableFloat64 `json:"load,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewHostMetrics instantiates a new HostMetrics object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewHostMetrics() *HostMetrics {
	this := HostMetrics{}
	return &this
}

// NewHostMetricsWithDefaults instantiates a new HostMetrics object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewHostMetricsWithDefaults() *HostMetrics {
	this := HostMetrics{}
	return &this
}

// GetCpu returns the Cpu field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *HostMetrics) GetCpu() float64 {
	if o == nil || o.Cpu.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Cpu.Get()
}

// GetCpuOk returns a tuple with the Cpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *HostMetrics) GetCpuOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Cpu.Get(), o.Cpu.IsSet()
}

// HasCpu returns a boolean if a field has been set.
func (o *HostMetrics) HasCpu() bool {
	return o != nil && o.Cpu.IsSet()
}

// SetCpu gets a reference to the given datadog.NullableFloat64 and assigns it to the Cpu field.
func (o *HostMetrics) SetCpu(v float64) {
	o.Cpu.Set(&v)
}

// SetCpuNil sets the value for Cpu to be an explicit nil.
func (o *HostMetrics) SetCpuNil() {
	o.Cpu.Set(nil)
}

// UnsetCpu ensures that no value is present for Cpu, not even an explicit nil.
func (o *HostMetrics) UnsetCpu() {
	o.Cpu.Unset()
}

// GetIowait returns the Iowait field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *HostMetrics) GetIowait() float64 {
	if o == nil || o.Iowait.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Iowait.Get()
}

// GetIowaitOk returns a tuple with the Iowait field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *HostMetrics) GetIowaitOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Iowait.Get(), o.Iowait.IsSet()
}

// HasIowait returns a boolean if a field has been set.
func (o *HostMetrics) HasIowait() bool {
	return o != nil && o.Iowait.IsSet()
}

// SetIowait gets a reference to the given datadog.NullableFloat64 and assigns it to the Iowait field.
func (o *HostMetrics) SetIowait(v float64) {
	o.Iowait.Set(&v)
}

// SetIowaitNil sets the value for Iowait to be an explicit nil.
func (o *HostMetrics) SetIowaitNil() {
	o.Iowait.Set(nil)
}

// UnsetIowait ensures that no value is present for Iowait, not even an explicit nil.
func (o *HostMetrics) UnsetIowait() {
	o.Iowait.Unset()
}

// GetLoad returns the Load field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *HostMetrics) GetLoad() float64 {
	if o == nil || o.Load.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Load.Get()
}

// GetLoadOk returns a tuple with the Load field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *HostMetrics) GetLoadOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Load.Get(), o.Load.IsSet()
}

// HasLoad returns a boolean if a field has been set.
func (o *HostMetrics) HasLoad() bool {
	return o != nil && o.Load.IsSet()
}

// SetLoad gets a reference to the given datadog.NullableFloat64 and assigns it to the Load field.
func (o *HostMetrics) SetLoad(v float64) {
	o.Load.Set(&v)
}

// SetLoadNil sets the value for Load to be an explicit nil.
func (o *HostMetrics) SetLoadNil() {
	o.Load.Set(nil)
}

// UnsetLoad ensures that no value is present for Load, not even an explicit nil.
func (o *HostMetrics) UnsetLoad() {
	o.Load.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o HostMetrics) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Cpu.IsSet() {
		toSerialize["cpu"] = o.Cpu.Get()
	}
	if o.Iowait.IsSet() {
		toSerialize["iowait"] = o.Iowait.Get()
	}
	if o.Load.IsSet() {
		toSerialize["load"] = o.Load.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *HostMetrics) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Cpu    datadog.NullableFloat64 `json:"cpu,omitempty"`
		Iowait datadog.NullableFloat64 `json:"iowait,omitempty"`
		Load   datadog.NullableFloat64 `json:"load,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cpu", "iowait", "load"})
	} else {
		return err
	}
	o.Cpu = all.Cpu
	o.Iowait = all.Iowait
	o.Load = all.Load

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
