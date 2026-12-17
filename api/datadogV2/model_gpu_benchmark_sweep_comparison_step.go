// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSweepComparisonStep A step of a sweep compared with another run at the same concurrency.
type GpuBenchmarkSweepComparisonStep struct {
	// Whether two runs measure the same thing. `settings_changed`: a field of the run definition differs; across benchmarks, only the workload and the request body count. `source_changed`: the settings match, but only one of the runs was imported, so they were measured from different networks.
	Comparability GpuBenchmarkComparability `json:"comparability"`
	// The step's concurrency.
	Concurrency int64 `json:"concurrency"`
	// Whether the runs belong to different benchmarks.
	CrossBenchmark bool `json:"cross_benchmark"`
	// The settings of the deployments' start captures that differ, matching groups by role. Null when either run has no capture. They never make the runs not comparable.
	DeploymentSettings []GpuBenchmarkDeploymentSettingDiff `json:"deployment_settings,omitempty"`
	// Deltas of the headline numbers.
	Metrics []GpuBenchmarkMetricDelta `json:"metrics"`
	// The step's run.
	RunId uuid.UUID `json:"run_id"`
	// The fields of the run definition that differ.
	Settings []GpuBenchmarkSettingDiff `json:"settings"`
	// How the run compared with was picked: `requested` with `with`, the benchmark's pinned `baseline`, or the `previous` completed run with the same definition.
	Source GpuBenchmarkComparisonSource `json:"source"`
	// A run against the run it is compared with: a `regression` if a headline number got significantly worse, an `improvement` if at least one got better and none worse, `neutral` if all are within noise, `not_comparable` if a run has no results or the settings differ.
	Verdict GpuBenchmarkVerdict `json:"verdict"`
	// Why the verdict is not_comparable, or the metrics behind it.
	VerdictReason *string `json:"verdict_reason,omitempty"`
	// The run compared with.
	WithRunId uuid.UUID `json:"with_run_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSweepComparisonStep instantiates a new GpuBenchmarkSweepComparisonStep object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSweepComparisonStep(comparability GpuBenchmarkComparability, concurrency int64, crossBenchmark bool, metrics []GpuBenchmarkMetricDelta, runId uuid.UUID, settings []GpuBenchmarkSettingDiff, source GpuBenchmarkComparisonSource, verdict GpuBenchmarkVerdict, withRunId uuid.UUID) *GpuBenchmarkSweepComparisonStep {
	this := GpuBenchmarkSweepComparisonStep{}
	this.Comparability = comparability
	this.Concurrency = concurrency
	this.CrossBenchmark = crossBenchmark
	this.Metrics = metrics
	this.RunId = runId
	this.Settings = settings
	this.Source = source
	this.Verdict = verdict
	this.WithRunId = withRunId
	return &this
}

// NewGpuBenchmarkSweepComparisonStepWithDefaults instantiates a new GpuBenchmarkSweepComparisonStep object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSweepComparisonStepWithDefaults() *GpuBenchmarkSweepComparisonStep {
	this := GpuBenchmarkSweepComparisonStep{}
	return &this
}

// GetComparability returns the Comparability field value.
func (o *GpuBenchmarkSweepComparisonStep) GetComparability() GpuBenchmarkComparability {
	if o == nil {
		var ret GpuBenchmarkComparability
		return ret
	}
	return o.Comparability
}

// GetComparabilityOk returns a tuple with the Comparability field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetComparabilityOk() (*GpuBenchmarkComparability, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Comparability, true
}

// SetComparability sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetComparability(v GpuBenchmarkComparability) {
	o.Comparability = v
}

// GetConcurrency returns the Concurrency field value.
func (o *GpuBenchmarkSweepComparisonStep) GetConcurrency() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Concurrency
}

// GetConcurrencyOk returns a tuple with the Concurrency field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetConcurrencyOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Concurrency, true
}

// SetConcurrency sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetConcurrency(v int64) {
	o.Concurrency = v
}

// GetCrossBenchmark returns the CrossBenchmark field value.
func (o *GpuBenchmarkSweepComparisonStep) GetCrossBenchmark() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.CrossBenchmark
}

// GetCrossBenchmarkOk returns a tuple with the CrossBenchmark field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetCrossBenchmarkOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CrossBenchmark, true
}

// SetCrossBenchmark sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetCrossBenchmark(v bool) {
	o.CrossBenchmark = v
}

// GetDeploymentSettings returns the DeploymentSettings field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *GpuBenchmarkSweepComparisonStep) GetDeploymentSettings() []GpuBenchmarkDeploymentSettingDiff {
	if o == nil {
		var ret []GpuBenchmarkDeploymentSettingDiff
		return ret
	}
	return o.DeploymentSettings
}

// GetDeploymentSettingsOk returns a tuple with the DeploymentSettings field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *GpuBenchmarkSweepComparisonStep) GetDeploymentSettingsOk() (*[]GpuBenchmarkDeploymentSettingDiff, bool) {
	if o == nil || o.DeploymentSettings == nil {
		return nil, false
	}
	return &o.DeploymentSettings, true
}

// HasDeploymentSettings returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepComparisonStep) HasDeploymentSettings() bool {
	return o != nil && o.DeploymentSettings != nil
}

// SetDeploymentSettings gets a reference to the given []GpuBenchmarkDeploymentSettingDiff and assigns it to the DeploymentSettings field.
func (o *GpuBenchmarkSweepComparisonStep) SetDeploymentSettings(v []GpuBenchmarkDeploymentSettingDiff) {
	o.DeploymentSettings = v
}

// GetMetrics returns the Metrics field value.
func (o *GpuBenchmarkSweepComparisonStep) GetMetrics() []GpuBenchmarkMetricDelta {
	if o == nil {
		var ret []GpuBenchmarkMetricDelta
		return ret
	}
	return o.Metrics
}

// GetMetricsOk returns a tuple with the Metrics field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetMetricsOk() (*[]GpuBenchmarkMetricDelta, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metrics, true
}

// SetMetrics sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetMetrics(v []GpuBenchmarkMetricDelta) {
	o.Metrics = v
}

// GetRunId returns the RunId field value.
func (o *GpuBenchmarkSweepComparisonStep) GetRunId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.RunId
}

// GetRunIdOk returns a tuple with the RunId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetRunIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RunId, true
}

// SetRunId sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetRunId(v uuid.UUID) {
	o.RunId = v
}

// GetSettings returns the Settings field value.
func (o *GpuBenchmarkSweepComparisonStep) GetSettings() []GpuBenchmarkSettingDiff {
	if o == nil {
		var ret []GpuBenchmarkSettingDiff
		return ret
	}
	return o.Settings
}

// GetSettingsOk returns a tuple with the Settings field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetSettingsOk() (*[]GpuBenchmarkSettingDiff, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Settings, true
}

// SetSettings sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetSettings(v []GpuBenchmarkSettingDiff) {
	o.Settings = v
}

// GetSource returns the Source field value.
func (o *GpuBenchmarkSweepComparisonStep) GetSource() GpuBenchmarkComparisonSource {
	if o == nil {
		var ret GpuBenchmarkComparisonSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetSourceOk() (*GpuBenchmarkComparisonSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetSource(v GpuBenchmarkComparisonSource) {
	o.Source = v
}

// GetVerdict returns the Verdict field value.
func (o *GpuBenchmarkSweepComparisonStep) GetVerdict() GpuBenchmarkVerdict {
	if o == nil {
		var ret GpuBenchmarkVerdict
		return ret
	}
	return o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetVerdictOk() (*GpuBenchmarkVerdict, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Verdict, true
}

// SetVerdict sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetVerdict(v GpuBenchmarkVerdict) {
	o.Verdict = v
}

// GetVerdictReason returns the VerdictReason field value if set, zero value otherwise.
func (o *GpuBenchmarkSweepComparisonStep) GetVerdictReason() string {
	if o == nil || o.VerdictReason == nil {
		var ret string
		return ret
	}
	return *o.VerdictReason
}

// GetVerdictReasonOk returns a tuple with the VerdictReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetVerdictReasonOk() (*string, bool) {
	if o == nil || o.VerdictReason == nil {
		return nil, false
	}
	return o.VerdictReason, true
}

// HasVerdictReason returns a boolean if a field has been set.
func (o *GpuBenchmarkSweepComparisonStep) HasVerdictReason() bool {
	return o != nil && o.VerdictReason != nil
}

// SetVerdictReason gets a reference to the given string and assigns it to the VerdictReason field.
func (o *GpuBenchmarkSweepComparisonStep) SetVerdictReason(v string) {
	o.VerdictReason = &v
}

// GetWithRunId returns the WithRunId field value.
func (o *GpuBenchmarkSweepComparisonStep) GetWithRunId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.WithRunId
}

// GetWithRunIdOk returns a tuple with the WithRunId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSweepComparisonStep) GetWithRunIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WithRunId, true
}

// SetWithRunId sets field value.
func (o *GpuBenchmarkSweepComparisonStep) SetWithRunId(v uuid.UUID) {
	o.WithRunId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSweepComparisonStep) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["comparability"] = o.Comparability
	toSerialize["concurrency"] = o.Concurrency
	toSerialize["cross_benchmark"] = o.CrossBenchmark
	if o.DeploymentSettings != nil {
		toSerialize["deployment_settings"] = o.DeploymentSettings
	}
	toSerialize["metrics"] = o.Metrics
	toSerialize["run_id"] = o.RunId
	toSerialize["settings"] = o.Settings
	toSerialize["source"] = o.Source
	toSerialize["verdict"] = o.Verdict
	if o.VerdictReason != nil {
		toSerialize["verdict_reason"] = o.VerdictReason
	}
	toSerialize["with_run_id"] = o.WithRunId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSweepComparisonStep) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Comparability      *GpuBenchmarkComparability          `json:"comparability"`
		Concurrency        *int64                              `json:"concurrency"`
		CrossBenchmark     *bool                               `json:"cross_benchmark"`
		DeploymentSettings []GpuBenchmarkDeploymentSettingDiff `json:"deployment_settings,omitempty"`
		Metrics            *[]GpuBenchmarkMetricDelta          `json:"metrics"`
		RunId              *uuid.UUID                          `json:"run_id"`
		Settings           *[]GpuBenchmarkSettingDiff          `json:"settings"`
		Source             *GpuBenchmarkComparisonSource       `json:"source"`
		Verdict            *GpuBenchmarkVerdict                `json:"verdict"`
		VerdictReason      *string                             `json:"verdict_reason,omitempty"`
		WithRunId          *uuid.UUID                          `json:"with_run_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Comparability == nil {
		return fmt.Errorf("required field comparability missing")
	}
	if all.Concurrency == nil {
		return fmt.Errorf("required field concurrency missing")
	}
	if all.CrossBenchmark == nil {
		return fmt.Errorf("required field cross_benchmark missing")
	}
	if all.Metrics == nil {
		return fmt.Errorf("required field metrics missing")
	}
	if all.RunId == nil {
		return fmt.Errorf("required field run_id missing")
	}
	if all.Settings == nil {
		return fmt.Errorf("required field settings missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.Verdict == nil {
		return fmt.Errorf("required field verdict missing")
	}
	if all.WithRunId == nil {
		return fmt.Errorf("required field with_run_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"comparability", "concurrency", "cross_benchmark", "deployment_settings", "metrics", "run_id", "settings", "source", "verdict", "verdict_reason", "with_run_id"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Comparability.IsValid() {
		hasInvalidField = true
	} else {
		o.Comparability = *all.Comparability
	}
	o.Concurrency = *all.Concurrency
	o.CrossBenchmark = *all.CrossBenchmark
	o.DeploymentSettings = all.DeploymentSettings
	o.Metrics = *all.Metrics
	o.RunId = *all.RunId
	o.Settings = *all.Settings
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
	o.VerdictReason = all.VerdictReason
	o.WithRunId = *all.WithRunId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
