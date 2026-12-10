// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepCreateAttributes Attributes of a sweep to start. A search takes a range, a curve its levels.
type GpuBenchmarkSweepCreateAttributes struct {
	// Concurrency levels, ascending and without repeats.
	ConcurrencyLevels []int64 `json:"concurrency_levels,omitempty"`
	// Share of requests within the targets a step needs to pass: greater than 0 and at most 1.
	GoodputThreshold *float64 `json:"goodput_threshold,omitempty"`
	// Kind of sweep. `search` finds the highest concurrency whose share of requests within the targets reaches `goodput_threshold`, and needs targets; `curve` runs every concurrency in `concurrency_levels`.
	Kind GpuBenchmarkSweepKind `json:"kind"`
	// Highest concurrency of a search, at least `min_concurrency`.
	MaxConcurrency *int64 `json:"max_concurrency,omitempty"`
	// Lowest concurrency of a search.
	MinConcurrency *int64 `json:"min_concurrency,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSweepCreateAttributes instantiates a new GpuBenchmarkSweepCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSweepCreateAttributes(kind GpuBenchmarkSweepKind) *GpuBenchmarkSweepCreateAttributes {
	this := GpuBenchmarkSweepCreateAttributes{}
	var goodputThreshold float64 = 0.95
	this.GoodputThreshold = &goodputThreshold
	this.Kind = kind
	var maxConcurrency int64 = 64
	this.MaxConcurrency = &maxConcurrency
	var minConcurrency int64 = 1
	this.MinConcurrency = &minConcurrency
	return &this
}

// NewGpuBenchmarkSweepCreateAttributesWithDefaults instantiates a new GpuBenchmarkSweepCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSweepCreateAttributesWithDefaults() *GpuBenchmarkSweepCreateAttributes {
	this := GpuBenchmarkSweepCreateAttributes{}
	var goodputThreshold float64 = 0.95
	this.GoodputThreshold = &goodputThreshold
	var maxConcurrency int64 = 64
	this.MaxConcurrency = &maxConcurrency
	var minConcurrency int64 = 1
	this.MinConcurrency = &minConcurrency
	return &this
}

// GetConcurrencyLevels returns the ConcurrencyLevels field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepCreateAttributes) GetConcurrencyLevels() []int64 {
	if o == nil || o.ConcurrencyLevels == nil {
		var ret []int64
		return ret
	}
	return o.ConcurrencyLevels
}

// GetConcurrencyLevelsOk returns a tuple with the ConcurrencyLevels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepCreateAttributes) GetConcurrencyLevelsOk() (*[]int64, bool) {
	if o == nil || o.ConcurrencyLevels == nil {
		return nil, false
	}
	return &o.ConcurrencyLevels, true
}

// HasConcurrencyLevels returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepCreateAttributes) HasConcurrencyLevels() bool {
	return o != nil && o.ConcurrencyLevels != nil
}

// SetConcurrencyLevels gets a reference to the given []int64 and assigns it to the ConcurrencyLevels field.
func (o *GpuBenchmarkSweepCreateAttributes) SetConcurrencyLevels(v []int64) {
	o.ConcurrencyLevels = v
}

// GetGoodputThreshold returns the GoodputThreshold field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepCreateAttributes) GetGoodputThreshold() float64 {
	if o == nil || o.GoodputThreshold == nil {
		var ret float64
		return ret
	}
	return *o.GoodputThreshold
}

// GetGoodputThresholdOk returns a tuple with the GoodputThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepCreateAttributes) GetGoodputThresholdOk() (*float64, bool) {
	if o == nil || o.GoodputThreshold == nil {
		return nil, false
	}
	return o.GoodputThreshold, true
}

// HasGoodputThreshold returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepCreateAttributes) HasGoodputThreshold() bool {
	return o != nil && o.GoodputThreshold != nil
}

// SetGoodputThreshold gets a reference to the given float64 and assigns it to the GoodputThreshold field.
func (o *GpuBenchmarkSweepCreateAttributes) SetGoodputThreshold(v float64) {
	o.GoodputThreshold = &v
}

// GetKind returns the Kind field value.
func (o *GpuBenchmarkSweepCreateAttributes) GetKind() GpuBenchmarkSweepKind {
	if o == nil {
		var ret GpuBenchmarkSweepKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepCreateAttributes) GetKindOk() (*GpuBenchmarkSweepKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *GpuBenchmarkSweepCreateAttributes) SetKind(v GpuBenchmarkSweepKind) {
	o.Kind = v
}

// GetMaxConcurrency returns the MaxConcurrency field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepCreateAttributes) GetMaxConcurrency() int64 {
	if o == nil || o.MaxConcurrency == nil {
		var ret int64
		return ret
	}
	return *o.MaxConcurrency
}

// GetMaxConcurrencyOk returns a tuple with the MaxConcurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepCreateAttributes) GetMaxConcurrencyOk() (*int64, bool) {
	if o == nil || o.MaxConcurrency == nil {
		return nil, false
	}
	return o.MaxConcurrency, true
}

// HasMaxConcurrency returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepCreateAttributes) HasMaxConcurrency() bool {
	return o != nil && o.MaxConcurrency != nil
}

// SetMaxConcurrency gets a reference to the given int64 and assigns it to the MaxConcurrency field.
func (o *GpuBenchmarkSweepCreateAttributes) SetMaxConcurrency(v int64) {
	o.MaxConcurrency = &v
}

// GetMinConcurrency returns the MinConcurrency field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepCreateAttributes) GetMinConcurrency() int64 {
	if o == nil || o.MinConcurrency == nil {
		var ret int64
		return ret
	}
	return *o.MinConcurrency
}

// GetMinConcurrencyOk returns a tuple with the MinConcurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepCreateAttributes) GetMinConcurrencyOk() (*int64, bool) {
	if o == nil || o.MinConcurrency == nil {
		return nil, false
	}
	return o.MinConcurrency, true
}

// HasMinConcurrency returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepCreateAttributes) HasMinConcurrency() bool {
	return o != nil && o.MinConcurrency != nil
}

// SetMinConcurrency gets a reference to the given int64 and assigns it to the MinConcurrency field.
func (o *GpuBenchmarkSweepCreateAttributes) SetMinConcurrency(v int64) {
	o.MinConcurrency = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSweepCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ConcurrencyLevels != nil {
		toSerialize["concurrency_levels"] = o.ConcurrencyLevels
	}
	if o.GoodputThreshold != nil {
		toSerialize["goodput_threshold"] = o.GoodputThreshold
	}
	toSerialize["kind"] = o.Kind
	if o.MaxConcurrency != nil {
		toSerialize["max_concurrency"] = o.MaxConcurrency
	}
	if o.MinConcurrency != nil {
		toSerialize["min_concurrency"] = o.MinConcurrency
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSweepCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConcurrencyLevels []int64                `json:"concurrency_levels,omitempty"`
		GoodputThreshold  *float64               `json:"goodput_threshold,omitempty"`
		Kind              *GpuBenchmarkSweepKind `json:"kind"`
		MaxConcurrency    *int64                 `json:"max_concurrency,omitempty"`
		MinConcurrency    *int64                 `json:"min_concurrency,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"concurrency_levels", "goodput_threshold", "kind", "max_concurrency", "min_concurrency"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ConcurrencyLevels = all.ConcurrencyLevels
	o.GoodputThreshold = all.GoodputThreshold
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	o.MaxConcurrency = all.MaxConcurrency
	o.MinConcurrency = all.MinConcurrency

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
