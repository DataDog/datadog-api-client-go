// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkGpu The GPUs behind the endpoint, as the benchmark declares them, for endpoints whose
// deployment configuration GPU Monitoring can't read, such as a hosted API. Sweep steps
// count GPUs from `count` when a run has no captured configuration, and runs are tagged
// `gpu_type` with `type`. Not part of the run definition. On update, it replaces the
// declared GPUs as a whole, and `{}` clears them.
type GpuBenchmarkGpu struct {
	// Number of GPUs that serve the endpoint.
	Count *int64 `json:"count,omitempty"`
	// Price of one GPU per hour, in US dollars.
	HourPriceUsd *float64 `json:"hour_price_usd,omitempty"`
	// The GPU model.
	Type *string `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkGpu instantiates a new GpuBenchmarkGpu object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkGpu() *GpuBenchmarkGpu {
	this := GpuBenchmarkGpu{}
	return &this
}

// NewGpuBenchmarkGpuWithDefaults instantiates a new GpuBenchmarkGpu object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkGpuWithDefaults() *GpuBenchmarkGpu {
	this := GpuBenchmarkGpu{}
	return &this
}

// GetCount returns the Count field value if set, zero value otherwise.
func (o *GpuBenchmarkGpu) GetCount() int64 {
	if o == nil || o.Count == nil {
		var ret int64
		return ret
	}
	return *o.Count
}

// GetCountOk returns a tuple with the Count field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkGpu) GetCountOk() (*int64, bool) {
	if o == nil || o.Count == nil {
		return nil, false
	}
	return o.Count, true
}

// HasCount returns a boolean if a field has been set.
func (o *GpuBenchmarkGpu) HasCount() bool {
	return o != nil && o.Count != nil
}

// SetCount gets a reference to the given int64 and assigns it to the Count field.
func (o *GpuBenchmarkGpu) SetCount(v int64) {
	o.Count = &v
}

// GetHourPriceUsd returns the HourPriceUsd field value if set, zero value otherwise.
func (o *GpuBenchmarkGpu) GetHourPriceUsd() float64 {
	if o == nil || o.HourPriceUsd == nil {
		var ret float64
		return ret
	}
	return *o.HourPriceUsd
}

// GetHourPriceUsdOk returns a tuple with the HourPriceUsd field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkGpu) GetHourPriceUsdOk() (*float64, bool) {
	if o == nil || o.HourPriceUsd == nil {
		return nil, false
	}
	return o.HourPriceUsd, true
}

// HasHourPriceUsd returns a boolean if a field has been set.
func (o *GpuBenchmarkGpu) HasHourPriceUsd() bool {
	return o != nil && o.HourPriceUsd != nil
}

// SetHourPriceUsd gets a reference to the given float64 and assigns it to the HourPriceUsd field.
func (o *GpuBenchmarkGpu) SetHourPriceUsd(v float64) {
	o.HourPriceUsd = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *GpuBenchmarkGpu) GetType() string {
	if o == nil || o.Type == nil {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkGpu) GetTypeOk() (*string, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *GpuBenchmarkGpu) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *GpuBenchmarkGpu) SetType(v string) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkGpu) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Count != nil {
		toSerialize["count"] = o.Count
	}
	if o.HourPriceUsd != nil {
		toSerialize["hour_price_usd"] = o.HourPriceUsd
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkGpu) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count        *int64   `json:"count,omitempty"`
		HourPriceUsd *float64 `json:"hour_price_usd,omitempty"`
		Type         *string  `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "hour_price_usd", "type"})
	} else {
		return err
	}
	o.Count = all.Count
	o.HourPriceUsd = all.HourPriceUsd
	o.Type = all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
