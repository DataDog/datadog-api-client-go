// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunVerdict The run compared with its benchmark's baseline or previous run. Only returned with a single run that has results.
type GpuBenchmarkRunVerdict struct {
	// Whether two runs measure the same thing. `settings_changed`: a field of the run definition differs; across benchmarks, only the workload and the request body count. `source_changed`: the settings match, but only one of the runs was imported, so they were measured from different networks.
	Comparability GpuBenchmarkComparability `json:"comparability"`
	// The run compared with.
	ComparedWithRunId uuid.UUID `json:"compared_with_run_id"`
	// Whether the run compared with belongs to another benchmark.
	CrossBenchmark bool `json:"cross_benchmark"`
	// Deltas of the headline numbers.
	Metrics []GpuBenchmarkMetricDelta `json:"metrics"`
	// Why the verdict is not_comparable, or the metrics behind it.
	Reason *string `json:"reason,omitempty"`
	// How the run compared with was picked: `requested` with `with`, the benchmark's pinned `baseline`, or the `previous` completed run with the same definition.
	Source GpuBenchmarkComparisonSource `json:"source"`
	// A run against the run it is compared with: a `regression` if a headline number got significantly worse, an `improvement` if at least one got better and none worse, `neutral` if all are within noise, `not_comparable` if a run has no results or the settings differ.
	Verdict GpuBenchmarkVerdict `json:"verdict"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkRunVerdict instantiates a new GpuBenchmarkRunVerdict object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkRunVerdict(comparability GpuBenchmarkComparability, comparedWithRunId uuid.UUID, crossBenchmark bool, metrics []GpuBenchmarkMetricDelta, source GpuBenchmarkComparisonSource, verdict GpuBenchmarkVerdict) *GpuBenchmarkRunVerdict {
	this := GpuBenchmarkRunVerdict{}
	this.Comparability = comparability
	this.ComparedWithRunId = comparedWithRunId
	this.CrossBenchmark = crossBenchmark
	this.Metrics = metrics
	this.Source = source
	this.Verdict = verdict
	return &this
}

// NewGpuBenchmarkRunVerdictWithDefaults instantiates a new GpuBenchmarkRunVerdict object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkRunVerdictWithDefaults() *GpuBenchmarkRunVerdict {
	this := GpuBenchmarkRunVerdict{}
	return &this
}

// GetComparability returns the Comparability field value.
func (o *GpuBenchmarkRunVerdict) GetComparability() GpuBenchmarkComparability {
	if o == nil {
		var ret GpuBenchmarkComparability
		return ret
	}
	return o.Comparability
}

// GetComparabilityOk returns a tuple with the Comparability field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetComparabilityOk() (*GpuBenchmarkComparability, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Comparability, true
}

// SetComparability sets field value.
func (o *GpuBenchmarkRunVerdict) SetComparability(v GpuBenchmarkComparability) {
	o.Comparability = v
}

// GetComparedWithRunId returns the ComparedWithRunId field value.
func (o *GpuBenchmarkRunVerdict) GetComparedWithRunId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ComparedWithRunId
}

// GetComparedWithRunIdOk returns a tuple with the ComparedWithRunId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetComparedWithRunIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ComparedWithRunId, true
}

// SetComparedWithRunId sets field value.
func (o *GpuBenchmarkRunVerdict) SetComparedWithRunId(v uuid.UUID) {
	o.ComparedWithRunId = v
}

// GetCrossBenchmark returns the CrossBenchmark field value.
func (o *GpuBenchmarkRunVerdict) GetCrossBenchmark() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.CrossBenchmark
}

// GetCrossBenchmarkOk returns a tuple with the CrossBenchmark field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetCrossBenchmarkOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CrossBenchmark, true
}

// SetCrossBenchmark sets field value.
func (o *GpuBenchmarkRunVerdict) SetCrossBenchmark(v bool) {
	o.CrossBenchmark = v
}

// GetMetrics returns the Metrics field value.
func (o *GpuBenchmarkRunVerdict) GetMetrics() []GpuBenchmarkMetricDelta {
	if o == nil {
		var ret []GpuBenchmarkMetricDelta
		return ret
	}
	return o.Metrics
}

// GetMetricsOk returns a tuple with the Metrics field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetMetricsOk() (*[]GpuBenchmarkMetricDelta, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metrics, true
}

// SetMetrics sets field value.
func (o *GpuBenchmarkRunVerdict) SetMetrics(v []GpuBenchmarkMetricDelta) {
	o.Metrics = v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *GpuBenchmarkRunVerdict) GetReason() string {
	if o == nil || o.Reason == nil {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetReasonOk() (*string, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *GpuBenchmarkRunVerdict) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given string and assigns it to the Reason field.
func (o *GpuBenchmarkRunVerdict) SetReason(v string) {
	o.Reason = &v
}

// GetSource returns the Source field value.
func (o *GpuBenchmarkRunVerdict) GetSource() GpuBenchmarkComparisonSource {
	if o == nil {
		var ret GpuBenchmarkComparisonSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetSourceOk() (*GpuBenchmarkComparisonSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *GpuBenchmarkRunVerdict) SetSource(v GpuBenchmarkComparisonSource) {
	o.Source = v
}

// GetVerdict returns the Verdict field value.
func (o *GpuBenchmarkRunVerdict) GetVerdict() GpuBenchmarkVerdict {
	if o == nil {
		var ret GpuBenchmarkVerdict
		return ret
	}
	return o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunVerdict) GetVerdictOk() (*GpuBenchmarkVerdict, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Verdict, true
}

// SetVerdict sets field value.
func (o *GpuBenchmarkRunVerdict) SetVerdict(v GpuBenchmarkVerdict) {
	o.Verdict = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkRunVerdict) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["comparability"] = o.Comparability
	toSerialize["compared_with_run_id"] = o.ComparedWithRunId
	toSerialize["cross_benchmark"] = o.CrossBenchmark
	toSerialize["metrics"] = o.Metrics
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	toSerialize["source"] = o.Source
	toSerialize["verdict"] = o.Verdict

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkRunVerdict) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Comparability     *GpuBenchmarkComparability    `json:"comparability"`
		ComparedWithRunId *uuid.UUID                    `json:"compared_with_run_id"`
		CrossBenchmark    *bool                         `json:"cross_benchmark"`
		Metrics           *[]GpuBenchmarkMetricDelta    `json:"metrics"`
		Reason            *string                       `json:"reason,omitempty"`
		Source            *GpuBenchmarkComparisonSource `json:"source"`
		Verdict           *GpuBenchmarkVerdict          `json:"verdict"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Comparability == nil {
		return fmt.Errorf("required field comparability missing")
	}
	if all.ComparedWithRunId == nil {
		return fmt.Errorf("required field compared_with_run_id missing")
	}
	if all.CrossBenchmark == nil {
		return fmt.Errorf("required field cross_benchmark missing")
	}
	if all.Metrics == nil {
		return fmt.Errorf("required field metrics missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.Verdict == nil {
		return fmt.Errorf("required field verdict missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"comparability", "compared_with_run_id", "cross_benchmark", "metrics", "reason", "source", "verdict"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Comparability.IsValid() {
		hasInvalidField = true
	} else {
		o.Comparability = *all.Comparability
	}
	o.ComparedWithRunId = *all.ComparedWithRunId
	o.CrossBenchmark = *all.CrossBenchmark
	o.Metrics = *all.Metrics
	o.Reason = all.Reason
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}
	if !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = *all.Verdict
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
