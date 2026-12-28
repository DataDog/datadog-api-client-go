// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQuerySampling How the sample used to compute the patterns relates to all matching logs. Only returned
// when `options.scaled` is `true`.
type LogsPatternsQuerySampling struct {
	// Whether the patterns were computed on a sample rather than on all matching logs.
	IsSampled bool `json:"is_sampled"`
	// Granularity that estimated counts are rounded to. `1` when counts are exact.
	Precision int64 `json:"precision"`
	// Number of logs sampled to compute the patterns.
	SampledLogCount int64 `json:"sampled_log_count"`
	// Share of the matching logs that were sampled, between 0 and 1.
	SamplingRate float64 `json:"sampling_rate"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternsQuerySampling instantiates a new LogsPatternsQuerySampling object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternsQuerySampling(isSampled bool, precision int64, sampledLogCount int64, samplingRate float64) *LogsPatternsQuerySampling {
	this := LogsPatternsQuerySampling{}
	this.IsSampled = isSampled
	this.Precision = precision
	this.SampledLogCount = sampledLogCount
	this.SamplingRate = samplingRate
	return &this
}

// NewLogsPatternsQuerySamplingWithDefaults instantiates a new LogsPatternsQuerySampling object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternsQuerySamplingWithDefaults() *LogsPatternsQuerySampling {
	this := LogsPatternsQuerySampling{}
	return &this
}

// GetIsSampled returns the IsSampled field value.
func (o *LogsPatternsQuerySampling) GetIsSampled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsSampled
}

// GetIsSampledOk returns a tuple with the IsSampled field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQuerySampling) GetIsSampledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsSampled, true
}

// SetIsSampled sets field value.
func (o *LogsPatternsQuerySampling) SetIsSampled(v bool) {
	o.IsSampled = v
}

// GetPrecision returns the Precision field value.
func (o *LogsPatternsQuerySampling) GetPrecision() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Precision
}

// GetPrecisionOk returns a tuple with the Precision field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQuerySampling) GetPrecisionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Precision, true
}

// SetPrecision sets field value.
func (o *LogsPatternsQuerySampling) SetPrecision(v int64) {
	o.Precision = v
}

// GetSampledLogCount returns the SampledLogCount field value.
func (o *LogsPatternsQuerySampling) GetSampledLogCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.SampledLogCount
}

// GetSampledLogCountOk returns a tuple with the SampledLogCount field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQuerySampling) GetSampledLogCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SampledLogCount, true
}

// SetSampledLogCount sets field value.
func (o *LogsPatternsQuerySampling) SetSampledLogCount(v int64) {
	o.SampledLogCount = v
}

// GetSamplingRate returns the SamplingRate field value.
func (o *LogsPatternsQuerySampling) GetSamplingRate() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.SamplingRate
}

// GetSamplingRateOk returns a tuple with the SamplingRate field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQuerySampling) GetSamplingRateOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SamplingRate, true
}

// SetSamplingRate sets field value.
func (o *LogsPatternsQuerySampling) SetSamplingRate(v float64) {
	o.SamplingRate = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternsQuerySampling) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["is_sampled"] = o.IsSampled
	toSerialize["precision"] = o.Precision
	toSerialize["sampled_log_count"] = o.SampledLogCount
	toSerialize["sampling_rate"] = o.SamplingRate

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternsQuerySampling) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsSampled       *bool    `json:"is_sampled"`
		Precision       *int64   `json:"precision"`
		SampledLogCount *int64   `json:"sampled_log_count"`
		SamplingRate    *float64 `json:"sampling_rate"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IsSampled == nil {
		return fmt.Errorf("required field is_sampled missing")
	}
	if all.Precision == nil {
		return fmt.Errorf("required field precision missing")
	}
	if all.SampledLogCount == nil {
		return fmt.Errorf("required field sampled_log_count missing")
	}
	if all.SamplingRate == nil {
		return fmt.Errorf("required field sampling_rate missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_sampled", "precision", "sampled_log_count", "sampling_rate"})
	} else {
		return err
	}
	o.IsSampled = *all.IsSampled
	o.Precision = *all.Precision
	o.SampledLogCount = *all.SampledLogCount
	o.SamplingRate = *all.SamplingRate

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
