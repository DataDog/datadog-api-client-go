// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDistribution A normal distribution of a count, such as tokens or turns.
type GpuBenchmarkDistribution struct {
	// Mean of the distribution.
	Mean int64 `json:"mean"`
	// Standard deviation of the distribution.
	Stddev *int64 `json:"stddev,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDistribution instantiates a new GpuBenchmarkDistribution object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDistribution(mean int64) *GpuBenchmarkDistribution {
	this := GpuBenchmarkDistribution{}
	this.Mean = mean
	var stddev int64 = 0
	this.Stddev = &stddev
	return &this
}

// NewGpuBenchmarkDistributionWithDefaults instantiates a new GpuBenchmarkDistribution object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDistributionWithDefaults() *GpuBenchmarkDistribution {
	this := GpuBenchmarkDistribution{}
	var stddev int64 = 0
	this.Stddev = &stddev
	return &this
}

// GetMean returns the Mean field value.
func (o *GpuBenchmarkDistribution) GetMean() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Mean
}

// GetMeanOk returns a tuple with the Mean field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDistribution) GetMeanOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mean, true
}

// SetMean sets field value.
func (o *GpuBenchmarkDistribution) SetMean(v int64) {
	o.Mean = v
}

// GetStddev returns the Stddev field value if set, zero value otherwise.
func (o *GpuBenchmarkDistribution) GetStddev() int64 {
	if o == nil || o.Stddev == nil {
		var ret int64
		return ret
	}
	return *o.Stddev
}

// GetStddevOk returns a tuple with the Stddev field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDistribution) GetStddevOk() (*int64, bool) {
	if o == nil || o.Stddev == nil {
		return nil, false
	}
	return o.Stddev, true
}

// HasStddev returns a boolean if a field has been set.
func (o *GpuBenchmarkDistribution) HasStddev() bool {
	return o != nil && o.Stddev != nil
}

// SetStddev gets a reference to the given int64 and assigns it to the Stddev field.
func (o *GpuBenchmarkDistribution) SetStddev(v int64) {
	o.Stddev = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDistribution) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["mean"] = o.Mean
	if o.Stddev != nil {
		toSerialize["stddev"] = o.Stddev
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDistribution) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Mean   *int64 `json:"mean"`
		Stddev *int64 `json:"stddev,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Mean == nil {
		return fmt.Errorf("required field mean missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"mean", "stddev"})
	} else {
		return err
	}
	o.Mean = *all.Mean
	o.Stddev = all.Stddev

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
