// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkLatencyStats Percentiles, mean and standard deviation of a latency over the successful requests, in milliseconds.
type GpuBenchmarkLatencyStats struct {
	// Mean.
	Mean *float64 `json:"mean,omitempty"`
	// Median.
	P50 *float64 `json:"p50,omitempty"`
	// 90th percentile.
	P90 *float64 `json:"p90,omitempty"`
	// 99th percentile.
	P99 *float64 `json:"p99,omitempty"`
	// Standard deviation.
	Std *float64 `json:"std,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkLatencyStats instantiates a new GpuBenchmarkLatencyStats object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkLatencyStats() *GpuBenchmarkLatencyStats {
	this := GpuBenchmarkLatencyStats{}
	return &this
}

// NewGpuBenchmarkLatencyStatsWithDefaults instantiates a new GpuBenchmarkLatencyStats object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkLatencyStatsWithDefaults() *GpuBenchmarkLatencyStats {
	this := GpuBenchmarkLatencyStats{}
	return &this
}

// GetMean returns the Mean field value if set, zero value otherwise.
func (o *GpuBenchmarkLatencyStats) GetMean() float64 {
	if o == nil || o.Mean == nil {
		var ret float64
		return ret
	}
	return *o.Mean
}

// GetMeanOk returns a tuple with the Mean field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLatencyStats) GetMeanOk() (*float64, bool) {
	if o == nil || o.Mean == nil {
		return nil, false
	}
	return o.Mean, true
}

// HasMean returns a boolean if a field has been set.
func (o *GpuBenchmarkLatencyStats) HasMean() bool {
	return o != nil && o.Mean != nil
}

// SetMean gets a reference to the given float64 and assigns it to the Mean field.
func (o *GpuBenchmarkLatencyStats) SetMean(v float64) {
	o.Mean = &v
}

// GetP50 returns the P50 field value if set, zero value otherwise.
func (o *GpuBenchmarkLatencyStats) GetP50() float64 {
	if o == nil || o.P50 == nil {
		var ret float64
		return ret
	}
	return *o.P50
}

// GetP50Ok returns a tuple with the P50 field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLatencyStats) GetP50Ok() (*float64, bool) {
	if o == nil || o.P50 == nil {
		return nil, false
	}
	return o.P50, true
}

// HasP50 returns a boolean if a field has been set.
func (o *GpuBenchmarkLatencyStats) HasP50() bool {
	return o != nil && o.P50 != nil
}

// SetP50 gets a reference to the given float64 and assigns it to the P50 field.
func (o *GpuBenchmarkLatencyStats) SetP50(v float64) {
	o.P50 = &v
}

// GetP90 returns the P90 field value if set, zero value otherwise.
func (o *GpuBenchmarkLatencyStats) GetP90() float64 {
	if o == nil || o.P90 == nil {
		var ret float64
		return ret
	}
	return *o.P90
}

// GetP90Ok returns a tuple with the P90 field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLatencyStats) GetP90Ok() (*float64, bool) {
	if o == nil || o.P90 == nil {
		return nil, false
	}
	return o.P90, true
}

// HasP90 returns a boolean if a field has been set.
func (o *GpuBenchmarkLatencyStats) HasP90() bool {
	return o != nil && o.P90 != nil
}

// SetP90 gets a reference to the given float64 and assigns it to the P90 field.
func (o *GpuBenchmarkLatencyStats) SetP90(v float64) {
	o.P90 = &v
}

// GetP99 returns the P99 field value if set, zero value otherwise.
func (o *GpuBenchmarkLatencyStats) GetP99() float64 {
	if o == nil || o.P99 == nil {
		var ret float64
		return ret
	}
	return *o.P99
}

// GetP99Ok returns a tuple with the P99 field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLatencyStats) GetP99Ok() (*float64, bool) {
	if o == nil || o.P99 == nil {
		return nil, false
	}
	return o.P99, true
}

// HasP99 returns a boolean if a field has been set.
func (o *GpuBenchmarkLatencyStats) HasP99() bool {
	return o != nil && o.P99 != nil
}

// SetP99 gets a reference to the given float64 and assigns it to the P99 field.
func (o *GpuBenchmarkLatencyStats) SetP99(v float64) {
	o.P99 = &v
}

// GetStd returns the Std field value if set, zero value otherwise.
func (o *GpuBenchmarkLatencyStats) GetStd() float64 {
	if o == nil || o.Std == nil {
		var ret float64
		return ret
	}
	return *o.Std
}

// GetStdOk returns a tuple with the Std field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLatencyStats) GetStdOk() (*float64, bool) {
	if o == nil || o.Std == nil {
		return nil, false
	}
	return o.Std, true
}

// HasStd returns a boolean if a field has been set.
func (o *GpuBenchmarkLatencyStats) HasStd() bool {
	return o != nil && o.Std != nil
}

// SetStd gets a reference to the given float64 and assigns it to the Std field.
func (o *GpuBenchmarkLatencyStats) SetStd(v float64) {
	o.Std = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkLatencyStats) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Mean != nil {
		toSerialize["mean"] = o.Mean
	}
	if o.P50 != nil {
		toSerialize["p50"] = o.P50
	}
	if o.P90 != nil {
		toSerialize["p90"] = o.P90
	}
	if o.P99 != nil {
		toSerialize["p99"] = o.P99
	}
	if o.Std != nil {
		toSerialize["std"] = o.Std
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkLatencyStats) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Mean *float64 `json:"mean,omitempty"`
		P50  *float64 `json:"p50,omitempty"`
		P90  *float64 `json:"p90,omitempty"`
		P99  *float64 `json:"p99,omitempty"`
		Std  *float64 `json:"std,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"mean", "p50", "p90", "p99", "std"})
	} else {
		return err
	}
	o.Mean = all.Mean
	o.P50 = all.P50
	o.P90 = all.P90
	o.P99 = all.P99
	o.Std = all.Std

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
