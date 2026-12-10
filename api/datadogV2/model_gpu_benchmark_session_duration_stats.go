// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSessionDurationStats Percentiles and mean of the end-to-end duration of the completed sessions, in seconds.
type GpuBenchmarkSessionDurationStats struct {
	// Mean.
	Mean *float64 `json:"mean,omitempty"`
	// Median.
	P50 *float64 `json:"p50,omitempty"`
	// 90th percentile.
	P90 *float64 `json:"p90,omitempty"`
	// 99th percentile.
	P99 *float64 `json:"p99,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSessionDurationStats instantiates a new GpuBenchmarkSessionDurationStats object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSessionDurationStats() *GpuBenchmarkSessionDurationStats {
	this := GpuBenchmarkSessionDurationStats{}
	return &this
}

// NewGpuBenchmarkSessionDurationStatsWithDefaults instantiates a new GpuBenchmarkSessionDurationStats object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSessionDurationStatsWithDefaults() *GpuBenchmarkSessionDurationStats {
	this := GpuBenchmarkSessionDurationStats{}
	return &this
}

// GetMean returns the Mean field value if set, zero value otherwise.
func (o *GpuBenchmarkSessionDurationStats) GetMean() float64 {
	if o == nil || o.Mean == nil {
		var ret float64
		return ret
	}
	return *o.Mean
}

// GetMeanOk returns a tuple with the Mean field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionDurationStats) GetMeanOk() (*float64, bool) {
	if o == nil || o.Mean == nil {
		return nil, false
	}
	return o.Mean, true
}

// HasMean returns a boolean if a field has been set.
func (o *GpuBenchmarkSessionDurationStats) HasMean() bool {
	return o != nil && o.Mean != nil
}

// SetMean gets a reference to the given float64 and assigns it to the Mean field.
func (o *GpuBenchmarkSessionDurationStats) SetMean(v float64) {
	o.Mean = &v
}

// GetP50 returns the P50 field value if set, zero value otherwise.
func (o *GpuBenchmarkSessionDurationStats) GetP50() float64 {
	if o == nil || o.P50 == nil {
		var ret float64
		return ret
	}
	return *o.P50
}

// GetP50Ok returns a tuple with the P50 field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionDurationStats) GetP50Ok() (*float64, bool) {
	if o == nil || o.P50 == nil {
		return nil, false
	}
	return o.P50, true
}

// HasP50 returns a boolean if a field has been set.
func (o *GpuBenchmarkSessionDurationStats) HasP50() bool {
	return o != nil && o.P50 != nil
}

// SetP50 gets a reference to the given float64 and assigns it to the P50 field.
func (o *GpuBenchmarkSessionDurationStats) SetP50(v float64) {
	o.P50 = &v
}

// GetP90 returns the P90 field value if set, zero value otherwise.
func (o *GpuBenchmarkSessionDurationStats) GetP90() float64 {
	if o == nil || o.P90 == nil {
		var ret float64
		return ret
	}
	return *o.P90
}

// GetP90Ok returns a tuple with the P90 field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionDurationStats) GetP90Ok() (*float64, bool) {
	if o == nil || o.P90 == nil {
		return nil, false
	}
	return o.P90, true
}

// HasP90 returns a boolean if a field has been set.
func (o *GpuBenchmarkSessionDurationStats) HasP90() bool {
	return o != nil && o.P90 != nil
}

// SetP90 gets a reference to the given float64 and assigns it to the P90 field.
func (o *GpuBenchmarkSessionDurationStats) SetP90(v float64) {
	o.P90 = &v
}

// GetP99 returns the P99 field value if set, zero value otherwise.
func (o *GpuBenchmarkSessionDurationStats) GetP99() float64 {
	if o == nil || o.P99 == nil {
		var ret float64
		return ret
	}
	return *o.P99
}

// GetP99Ok returns a tuple with the P99 field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSessionDurationStats) GetP99Ok() (*float64, bool) {
	if o == nil || o.P99 == nil {
		return nil, false
	}
	return o.P99, true
}

// HasP99 returns a boolean if a field has been set.
func (o *GpuBenchmarkSessionDurationStats) HasP99() bool {
	return o != nil && o.P99 != nil
}

// SetP99 gets a reference to the given float64 and assigns it to the P99 field.
func (o *GpuBenchmarkSessionDurationStats) SetP99(v float64) {
	o.P99 = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSessionDurationStats) MarshalJSON() ([]byte, error) {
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

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSessionDurationStats) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Mean *float64 `json:"mean,omitempty"`
		P50  *float64 `json:"p50,omitempty"`
		P90  *float64 `json:"p90,omitempty"`
		P99  *float64 `json:"p99,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"mean", "p50", "p90", "p99"})
	} else {
		return err
	}
	o.Mean = all.Mean
	o.P50 = all.P50
	o.P90 = all.P90
	o.P99 = all.P99

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
