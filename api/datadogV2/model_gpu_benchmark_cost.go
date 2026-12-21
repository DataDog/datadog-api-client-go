// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkCost Estimated cost of the GPUs serving the run, at the run's load: every GPU of the
// deployment as the run started (or else the benchmark's declared GPUs) counts for the
// whole time, and input tokens, CPU, networking, storage and idle time are left out. Set
// only when every GPU has a price: the benchmark's `gpu.hour_price_usd`, a Cloud Cost
// Management catalog price, or a list price. Computed when the run is read, so price updates
// apply to past runs.
type GpuBenchmarkCost struct {
	// The priced GPUs, by role.
	Gpus []GpuBenchmarkCostGpus `json:"gpus"`
	// Where the price comes from. `benchmark` is the benchmark's `gpu.hour_price_usd`;
	// `cloud_cost_management` is Cloud Cost Management's on-demand catalog price of each GPU's
	// instance; `list_price` is an on-demand cloud list price for the GPU model, used for at
	// least one GPU.
	Source GpuBenchmarkCostSource `json:"source"`
	// Price of all the deployment's GPUs for an hour, in US dollars.
	UsdPerHour float64 `json:"usd_per_hour"`
	// Cost of one million output tokens at the run's output throughput, in US dollars. Set once the run's results are recorded.
	UsdPerMillionOutputTokens *float64 `json:"usd_per_million_output_tokens,omitempty"`
	// Cost of one million input and output tokens at the run's total throughput, in US dollars. Set once the run's results are recorded.
	UsdPerMillionTotalTokens *float64 `json:"usd_per_million_total_tokens,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkCost instantiates a new GpuBenchmarkCost object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkCost(gpus []GpuBenchmarkCostGpus, source GpuBenchmarkCostSource, usdPerHour float64) *GpuBenchmarkCost {
	this := GpuBenchmarkCost{}
	this.Gpus = gpus
	this.Source = source
	this.UsdPerHour = usdPerHour
	return &this
}

// NewGpuBenchmarkCostWithDefaults instantiates a new GpuBenchmarkCost object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkCostWithDefaults() *GpuBenchmarkCost {
	this := GpuBenchmarkCost{}
	return &this
}

// GetGpus returns the Gpus field value.
func (o *GpuBenchmarkCost) GetGpus() []GpuBenchmarkCostGpus {
	if o == nil {
		var ret []GpuBenchmarkCostGpus
		return ret
	}
	return o.Gpus
}

// GetGpusOk returns a tuple with the Gpus field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCost) GetGpusOk() (*[]GpuBenchmarkCostGpus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Gpus, true
}

// SetGpus sets field value.
func (o *GpuBenchmarkCost) SetGpus(v []GpuBenchmarkCostGpus) {
	o.Gpus = v
}

// GetSource returns the Source field value.
func (o *GpuBenchmarkCost) GetSource() GpuBenchmarkCostSource {
	if o == nil {
		var ret GpuBenchmarkCostSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCost) GetSourceOk() (*GpuBenchmarkCostSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *GpuBenchmarkCost) SetSource(v GpuBenchmarkCostSource) {
	o.Source = v
}

// GetUsdPerHour returns the UsdPerHour field value.
func (o *GpuBenchmarkCost) GetUsdPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.UsdPerHour
}

// GetUsdPerHourOk returns a tuple with the UsdPerHour field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCost) GetUsdPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UsdPerHour, true
}

// SetUsdPerHour sets field value.
func (o *GpuBenchmarkCost) SetUsdPerHour(v float64) {
	o.UsdPerHour = v
}

// GetUsdPerMillionOutputTokens returns the UsdPerMillionOutputTokens field value if set, zero value otherwise.
func (o *GpuBenchmarkCost) GetUsdPerMillionOutputTokens() float64 {
	if o == nil || o.UsdPerMillionOutputTokens == nil {
		var ret float64
		return ret
	}
	return *o.UsdPerMillionOutputTokens
}

// GetUsdPerMillionOutputTokensOk returns a tuple with the UsdPerMillionOutputTokens field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCost) GetUsdPerMillionOutputTokensOk() (*float64, bool) {
	if o == nil || o.UsdPerMillionOutputTokens == nil {
		return nil, false
	}
	return o.UsdPerMillionOutputTokens, true
}

// HasUsdPerMillionOutputTokens returns a boolean if a field has been set.
func (o *GpuBenchmarkCost) HasUsdPerMillionOutputTokens() bool {
	return o != nil && o.UsdPerMillionOutputTokens != nil
}

// SetUsdPerMillionOutputTokens gets a reference to the given float64 and assigns it to the UsdPerMillionOutputTokens field.
func (o *GpuBenchmarkCost) SetUsdPerMillionOutputTokens(v float64) {
	o.UsdPerMillionOutputTokens = &v
}

// GetUsdPerMillionTotalTokens returns the UsdPerMillionTotalTokens field value if set, zero value otherwise.
func (o *GpuBenchmarkCost) GetUsdPerMillionTotalTokens() float64 {
	if o == nil || o.UsdPerMillionTotalTokens == nil {
		var ret float64
		return ret
	}
	return *o.UsdPerMillionTotalTokens
}

// GetUsdPerMillionTotalTokensOk returns a tuple with the UsdPerMillionTotalTokens field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCost) GetUsdPerMillionTotalTokensOk() (*float64, bool) {
	if o == nil || o.UsdPerMillionTotalTokens == nil {
		return nil, false
	}
	return o.UsdPerMillionTotalTokens, true
}

// HasUsdPerMillionTotalTokens returns a boolean if a field has been set.
func (o *GpuBenchmarkCost) HasUsdPerMillionTotalTokens() bool {
	return o != nil && o.UsdPerMillionTotalTokens != nil
}

// SetUsdPerMillionTotalTokens gets a reference to the given float64 and assigns it to the UsdPerMillionTotalTokens field.
func (o *GpuBenchmarkCost) SetUsdPerMillionTotalTokens(v float64) {
	o.UsdPerMillionTotalTokens = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkCost) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["gpus"] = o.Gpus
	toSerialize["source"] = o.Source
	toSerialize["usd_per_hour"] = o.UsdPerHour
	if o.UsdPerMillionOutputTokens != nil {
		toSerialize["usd_per_million_output_tokens"] = o.UsdPerMillionOutputTokens
	}
	if o.UsdPerMillionTotalTokens != nil {
		toSerialize["usd_per_million_total_tokens"] = o.UsdPerMillionTotalTokens
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkCost) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Gpus                      *[]GpuBenchmarkCostGpus `json:"gpus"`
		Source                    *GpuBenchmarkCostSource `json:"source"`
		UsdPerHour                *float64                `json:"usd_per_hour"`
		UsdPerMillionOutputTokens *float64                `json:"usd_per_million_output_tokens,omitempty"`
		UsdPerMillionTotalTokens  *float64                `json:"usd_per_million_total_tokens,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Gpus == nil {
		return fmt.Errorf("required field gpus missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.UsdPerHour == nil {
		return fmt.Errorf("required field usd_per_hour missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"gpus", "source", "usd_per_hour", "usd_per_million_output_tokens", "usd_per_million_total_tokens"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Gpus = *all.Gpus
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}
	o.UsdPerHour = *all.UsdPerHour
	o.UsdPerMillionOutputTokens = all.UsdPerMillionOutputTokens
	o.UsdPerMillionTotalTokens = all.UsdPerMillionTotalTokens

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
