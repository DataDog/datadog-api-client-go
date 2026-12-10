// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkMetricDelta One headline number of both runs. `base` is the run compared with.
type GpuBenchmarkMetricDelta struct {
	// The value of the run compared with.
	Base *float64 `json:"base,omitempty"`
	// Whether the change is an improvement. Omitted when it is within noise.
	Better *bool `json:"better,omitempty"`
	// (value − base) ÷ base, in percent.
	DeltaPct *float64 `json:"delta_pct,omitempty"`
	// Whether a higher value is better, as for throughput, or worse, as for latency.
	HigherIsBetter bool `json:"higher_is_better"`
	// The metric: `ttft_p50_ms`, `itl_p90_ms`, `interactivity_p50` (1000 ÷ time per output token), `output_token_throughput`, `session_e2e_p50_s`, `cost_per_million_output_tokens_usd` and others.
	Metric string `json:"metric"`
	// The p-value of the Welch t-test, for means.
	PValue *float64 `json:"p_value,omitempty"`
	// Whether a delta is beyond noise: the Welch t-test (p < 0.05) for means, a 2% band otherwise.
	Significance *GpuBenchmarkMetricSignificance `json:"significance,omitempty"`
	// The value of the run.
	Value *float64 `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkMetricDelta instantiates a new GpuBenchmarkMetricDelta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkMetricDelta(higherIsBetter bool, metric string) *GpuBenchmarkMetricDelta {
	this := GpuBenchmarkMetricDelta{}
	this.HigherIsBetter = higherIsBetter
	this.Metric = metric
	return &this
}

// NewGpuBenchmarkMetricDeltaWithDefaults instantiates a new GpuBenchmarkMetricDelta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkMetricDeltaWithDefaults() *GpuBenchmarkMetricDelta {
	this := GpuBenchmarkMetricDelta{}
	return &this
}

// GetBase returns the Base field value if set, zero value otherwise.
func (o *GpuBenchmarkMetricDelta) GetBase() float64 {
	if o == nil || o.Base == nil {
		var ret float64
		return ret
	}
	return *o.Base
}

// GetBaseOk returns a tuple with the Base field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetBaseOk() (*float64, bool) {
	if o == nil || o.Base == nil {
		return nil, false
	}
	return o.Base, true
}

// HasBase returns a boolean if a field has been set.
func (o *GpuBenchmarkMetricDelta) HasBase() bool {
	return o != nil && o.Base != nil
}

// SetBase gets a reference to the given float64 and assigns it to the Base field.
func (o *GpuBenchmarkMetricDelta) SetBase(v float64) {
	o.Base = &v
}

// GetBetter returns the Better field value if set, zero value otherwise.
func (o *GpuBenchmarkMetricDelta) GetBetter() bool {
	if o == nil || o.Better == nil {
		var ret bool
		return ret
	}
	return *o.Better
}

// GetBetterOk returns a tuple with the Better field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetBetterOk() (*bool, bool) {
	if o == nil || o.Better == nil {
		return nil, false
	}
	return o.Better, true
}

// HasBetter returns a boolean if a field has been set.
func (o *GpuBenchmarkMetricDelta) HasBetter() bool {
	return o != nil && o.Better != nil
}

// SetBetter gets a reference to the given bool and assigns it to the Better field.
func (o *GpuBenchmarkMetricDelta) SetBetter(v bool) {
	o.Better = &v
}

// GetDeltaPct returns the DeltaPct field value if set, zero value otherwise.
func (o *GpuBenchmarkMetricDelta) GetDeltaPct() float64 {
	if o == nil || o.DeltaPct == nil {
		var ret float64
		return ret
	}
	return *o.DeltaPct
}

// GetDeltaPctOk returns a tuple with the DeltaPct field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetDeltaPctOk() (*float64, bool) {
	if o == nil || o.DeltaPct == nil {
		return nil, false
	}
	return o.DeltaPct, true
}

// HasDeltaPct returns a boolean if a field has been set.
func (o *GpuBenchmarkMetricDelta) HasDeltaPct() bool {
	return o != nil && o.DeltaPct != nil
}

// SetDeltaPct gets a reference to the given float64 and assigns it to the DeltaPct field.
func (o *GpuBenchmarkMetricDelta) SetDeltaPct(v float64) {
	o.DeltaPct = &v
}

// GetHigherIsBetter returns the HigherIsBetter field value.
func (o *GpuBenchmarkMetricDelta) GetHigherIsBetter() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.HigherIsBetter
}

// GetHigherIsBetterOk returns a tuple with the HigherIsBetter field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetHigherIsBetterOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HigherIsBetter, true
}

// SetHigherIsBetter sets field value.
func (o *GpuBenchmarkMetricDelta) SetHigherIsBetter(v bool) {
	o.HigherIsBetter = v
}

// GetMetric returns the Metric field value.
func (o *GpuBenchmarkMetricDelta) GetMetric() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Metric
}

// GetMetricOk returns a tuple with the Metric field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetMetricOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metric, true
}

// SetMetric sets field value.
func (o *GpuBenchmarkMetricDelta) SetMetric(v string) {
	o.Metric = v
}

// GetPValue returns the PValue field value if set, zero value otherwise.
func (o *GpuBenchmarkMetricDelta) GetPValue() float64 {
	if o == nil || o.PValue == nil {
		var ret float64
		return ret
	}
	return *o.PValue
}

// GetPValueOk returns a tuple with the PValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetPValueOk() (*float64, bool) {
	if o == nil || o.PValue == nil {
		return nil, false
	}
	return o.PValue, true
}

// HasPValue returns a boolean if a field has been set.
func (o *GpuBenchmarkMetricDelta) HasPValue() bool {
	return o != nil && o.PValue != nil
}

// SetPValue gets a reference to the given float64 and assigns it to the PValue field.
func (o *GpuBenchmarkMetricDelta) SetPValue(v float64) {
	o.PValue = &v
}

// GetSignificance returns the Significance field value if set, zero value otherwise.
func (o *GpuBenchmarkMetricDelta) GetSignificance() GpuBenchmarkMetricSignificance {
	if o == nil || o.Significance == nil {
		var ret GpuBenchmarkMetricSignificance
		return ret
	}
	return *o.Significance
}

// GetSignificanceOk returns a tuple with the Significance field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetSignificanceOk() (*GpuBenchmarkMetricSignificance, bool) {
	if o == nil || o.Significance == nil {
		return nil, false
	}
	return o.Significance, true
}

// HasSignificance returns a boolean if a field has been set.
func (o *GpuBenchmarkMetricDelta) HasSignificance() bool {
	return o != nil && o.Significance != nil
}

// SetSignificance gets a reference to the given GpuBenchmarkMetricSignificance and assigns it to the Significance field.
func (o *GpuBenchmarkMetricDelta) SetSignificance(v GpuBenchmarkMetricSignificance) {
	o.Significance = &v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *GpuBenchmarkMetricDelta) GetValue() float64 {
	if o == nil || o.Value == nil {
		var ret float64
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkMetricDelta) GetValueOk() (*float64, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *GpuBenchmarkMetricDelta) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given float64 and assigns it to the Value field.
func (o *GpuBenchmarkMetricDelta) SetValue(v float64) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkMetricDelta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Base != nil {
		toSerialize["base"] = o.Base
	}
	if o.Better != nil {
		toSerialize["better"] = o.Better
	}
	if o.DeltaPct != nil {
		toSerialize["delta_pct"] = o.DeltaPct
	}
	toSerialize["higher_is_better"] = o.HigherIsBetter
	toSerialize["metric"] = o.Metric
	if o.PValue != nil {
		toSerialize["p_value"] = o.PValue
	}
	if o.Significance != nil {
		toSerialize["significance"] = o.Significance
	}
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkMetricDelta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Base           *float64                        `json:"base,omitempty"`
		Better         *bool                           `json:"better,omitempty"`
		DeltaPct       *float64                        `json:"delta_pct,omitempty"`
		HigherIsBetter *bool                           `json:"higher_is_better"`
		Metric         *string                         `json:"metric"`
		PValue         *float64                        `json:"p_value,omitempty"`
		Significance   *GpuBenchmarkMetricSignificance `json:"significance,omitempty"`
		Value          *float64                        `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.HigherIsBetter == nil {
		return fmt.Errorf("required field higher_is_better missing")
	}
	if all.Metric == nil {
		return fmt.Errorf("required field metric missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"base", "better", "delta_pct", "higher_is_better", "metric", "p_value", "significance", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Base = all.Base
	o.Better = all.Better
	o.DeltaPct = all.DeltaPct
	o.HigherIsBetter = *all.HigherIsBetter
	o.Metric = *all.Metric
	o.PValue = all.PValue
	if all.Significance != nil && !all.Significance.IsValid() {
		hasInvalidField = true
	} else {
		o.Significance = all.Significance
	}
	o.Value = all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
