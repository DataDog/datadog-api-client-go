// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkWorkload The traffic of a run: synthetic prompts, a scenario, or the organization's own dataset. Part of the run definition. On update, it replaces the stored workload as a whole.
type GpuBenchmarkWorkload struct {
	// Number of requests in flight at once: 1 to 1024, or with a scenario, the number of sessions replayed at once, 1 to 128.
	Concurrency int64 `json:"concurrency"`
	// A dataset of the organization, replayed instead of synthetic prompts: `input_tokens`,
	// `output_tokens`, `turns` and `dataset_entries` keep their values but are ignored. Not
	// allowed with a scenario. The dataset must be ready, and where the benchmark runs: an
	// uploaded dataset for runs from Datadog, a dataset in the same cluster for runs in a
	// cluster.
	Dataset *GpuBenchmarkWorkloadDataset `json:"dataset,omitempty"`
	// Number of synthetic conversations generated and cycled through.
	DatasetEntries *int64 `json:"dataset_entries,omitempty"`
	// Pins each replayed request's `min_tokens` to its recorded output length, so that a server that ends responses early, for example after a tool call despite `ignore_eos`, still generates the recorded tokens. Only with `scenario` or `dataset`.
	ForceMinTokens *bool `json:"force_min_tokens,omitempty"`
	// A normal distribution of a count, such as tokens or turns.
	InputTokens GpuBenchmarkDistribution `json:"input_tokens"`
	// A normal distribution of a count, such as tokens or turns.
	OutputTokens GpuBenchmarkDistribution `json:"output_tokens"`
	// Seed of prompt generation, so that runs send the same prompts. Unset leaves runs unseeded, except a scenario's, which default to 42.
	RandomSeed *int64 `json:"random_seed,omitempty"`
	// Number of requests measured. Every turn of a conversation counts.
	RequestCount int64 `json:"request_count"`
	// A named AIPerf scenario, which fixes everything but the load.
	Scenario *GpuBenchmarkScenario `json:"scenario,omitempty"`
	// A normal distribution of a count, such as tokens or turns.
	Turns *GpuBenchmarkDistribution `json:"turns,omitempty"`
	// Concurrency of the warm-up phase. Defaults to `concurrency`.
	WarmupConcurrency *int64 `json:"warmup_concurrency,omitempty"`
	// Number of requests sent before measuring.
	WarmupRequestCount int64 `json:"warmup_request_count"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkWorkload instantiates a new GpuBenchmarkWorkload object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkWorkload(concurrency int64, inputTokens GpuBenchmarkDistribution, outputTokens GpuBenchmarkDistribution, requestCount int64, warmupRequestCount int64) *GpuBenchmarkWorkload {
	this := GpuBenchmarkWorkload{}
	this.Concurrency = concurrency
	var datasetEntries int64 = 1000
	this.DatasetEntries = &datasetEntries
	var forceMinTokens bool = false
	this.ForceMinTokens = &forceMinTokens
	this.InputTokens = inputTokens
	this.OutputTokens = outputTokens
	this.RequestCount = requestCount
	this.WarmupRequestCount = warmupRequestCount
	return &this
}

// NewGpuBenchmarkWorkloadWithDefaults instantiates a new GpuBenchmarkWorkload object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkWorkloadWithDefaults() *GpuBenchmarkWorkload {
	this := GpuBenchmarkWorkload{}
	var datasetEntries int64 = 1000
	this.DatasetEntries = &datasetEntries
	var forceMinTokens bool = false
	this.ForceMinTokens = &forceMinTokens
	return &this
}

// GetConcurrency returns the Concurrency field value.
func (o *GpuBenchmarkWorkload) GetConcurrency() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Concurrency
}

// GetConcurrencyOk returns a tuple with the Concurrency field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetConcurrencyOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Concurrency, true
}

// SetConcurrency sets field value.
func (o *GpuBenchmarkWorkload) SetConcurrency(v int64) {
	o.Concurrency = v
}

// GetDataset returns the Dataset field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetDataset() GpuBenchmarkWorkloadDataset {
	if o == nil || o.Dataset == nil {
		var ret GpuBenchmarkWorkloadDataset
		return ret
	}
	return *o.Dataset
}

// GetDatasetOk returns a tuple with the Dataset field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetDatasetOk() (*GpuBenchmarkWorkloadDataset, bool) {
	if o == nil || o.Dataset == nil {
		return nil, false
	}
	return o.Dataset, true
}

// HasDataset returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasDataset() bool {
	return o != nil && o.Dataset != nil
}

// SetDataset gets a reference to the given GpuBenchmarkWorkloadDataset and assigns it to the Dataset field.
func (o *GpuBenchmarkWorkload) SetDataset(v GpuBenchmarkWorkloadDataset) {
	o.Dataset = &v
}

// GetDatasetEntries returns the DatasetEntries field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetDatasetEntries() int64 {
	if o == nil || o.DatasetEntries == nil {
		var ret int64
		return ret
	}
	return *o.DatasetEntries
}

// GetDatasetEntriesOk returns a tuple with the DatasetEntries field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetDatasetEntriesOk() (*int64, bool) {
	if o == nil || o.DatasetEntries == nil {
		return nil, false
	}
	return o.DatasetEntries, true
}

// HasDatasetEntries returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasDatasetEntries() bool {
	return o != nil && o.DatasetEntries != nil
}

// SetDatasetEntries gets a reference to the given int64 and assigns it to the DatasetEntries field.
func (o *GpuBenchmarkWorkload) SetDatasetEntries(v int64) {
	o.DatasetEntries = &v
}

// GetForceMinTokens returns the ForceMinTokens field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetForceMinTokens() bool {
	if o == nil || o.ForceMinTokens == nil {
		var ret bool
		return ret
	}
	return *o.ForceMinTokens
}

// GetForceMinTokensOk returns a tuple with the ForceMinTokens field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetForceMinTokensOk() (*bool, bool) {
	if o == nil || o.ForceMinTokens == nil {
		return nil, false
	}
	return o.ForceMinTokens, true
}

// HasForceMinTokens returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasForceMinTokens() bool {
	return o != nil && o.ForceMinTokens != nil
}

// SetForceMinTokens gets a reference to the given bool and assigns it to the ForceMinTokens field.
func (o *GpuBenchmarkWorkload) SetForceMinTokens(v bool) {
	o.ForceMinTokens = &v
}

// GetInputTokens returns the InputTokens field value.
func (o *GpuBenchmarkWorkload) GetInputTokens() GpuBenchmarkDistribution {
	if o == nil {
		var ret GpuBenchmarkDistribution
		return ret
	}
	return o.InputTokens
}

// GetInputTokensOk returns a tuple with the InputTokens field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetInputTokensOk() (*GpuBenchmarkDistribution, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InputTokens, true
}

// SetInputTokens sets field value.
func (o *GpuBenchmarkWorkload) SetInputTokens(v GpuBenchmarkDistribution) {
	o.InputTokens = v
}

// GetOutputTokens returns the OutputTokens field value.
func (o *GpuBenchmarkWorkload) GetOutputTokens() GpuBenchmarkDistribution {
	if o == nil {
		var ret GpuBenchmarkDistribution
		return ret
	}
	return o.OutputTokens
}

// GetOutputTokensOk returns a tuple with the OutputTokens field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetOutputTokensOk() (*GpuBenchmarkDistribution, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OutputTokens, true
}

// SetOutputTokens sets field value.
func (o *GpuBenchmarkWorkload) SetOutputTokens(v GpuBenchmarkDistribution) {
	o.OutputTokens = v
}

// GetRandomSeed returns the RandomSeed field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetRandomSeed() int64 {
	if o == nil || o.RandomSeed == nil {
		var ret int64
		return ret
	}
	return *o.RandomSeed
}

// GetRandomSeedOk returns a tuple with the RandomSeed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetRandomSeedOk() (*int64, bool) {
	if o == nil || o.RandomSeed == nil {
		return nil, false
	}
	return o.RandomSeed, true
}

// HasRandomSeed returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasRandomSeed() bool {
	return o != nil && o.RandomSeed != nil
}

// SetRandomSeed gets a reference to the given int64 and assigns it to the RandomSeed field.
func (o *GpuBenchmarkWorkload) SetRandomSeed(v int64) {
	o.RandomSeed = &v
}

// GetRequestCount returns the RequestCount field value.
func (o *GpuBenchmarkWorkload) GetRequestCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RequestCount
}

// GetRequestCountOk returns a tuple with the RequestCount field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetRequestCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RequestCount, true
}

// SetRequestCount sets field value.
func (o *GpuBenchmarkWorkload) SetRequestCount(v int64) {
	o.RequestCount = v
}

// GetScenario returns the Scenario field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetScenario() GpuBenchmarkScenario {
	if o == nil || o.Scenario == nil {
		var ret GpuBenchmarkScenario
		return ret
	}
	return *o.Scenario
}

// GetScenarioOk returns a tuple with the Scenario field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetScenarioOk() (*GpuBenchmarkScenario, bool) {
	if o == nil || o.Scenario == nil {
		return nil, false
	}
	return o.Scenario, true
}

// HasScenario returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasScenario() bool {
	return o != nil && o.Scenario != nil
}

// SetScenario gets a reference to the given GpuBenchmarkScenario and assigns it to the Scenario field.
func (o *GpuBenchmarkWorkload) SetScenario(v GpuBenchmarkScenario) {
	o.Scenario = &v
}

// GetTurns returns the Turns field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetTurns() GpuBenchmarkDistribution {
	if o == nil || o.Turns == nil {
		var ret GpuBenchmarkDistribution
		return ret
	}
	return *o.Turns
}

// GetTurnsOk returns a tuple with the Turns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetTurnsOk() (*GpuBenchmarkDistribution, bool) {
	if o == nil || o.Turns == nil {
		return nil, false
	}
	return o.Turns, true
}

// HasTurns returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasTurns() bool {
	return o != nil && o.Turns != nil
}

// SetTurns gets a reference to the given GpuBenchmarkDistribution and assigns it to the Turns field.
func (o *GpuBenchmarkWorkload) SetTurns(v GpuBenchmarkDistribution) {
	o.Turns = &v
}

// GetWarmupConcurrency returns the WarmupConcurrency field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkload) GetWarmupConcurrency() int64 {
	if o == nil || o.WarmupConcurrency == nil {
		var ret int64
		return ret
	}
	return *o.WarmupConcurrency
}

// GetWarmupConcurrencyOk returns a tuple with the WarmupConcurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetWarmupConcurrencyOk() (*int64, bool) {
	if o == nil || o.WarmupConcurrency == nil {
		return nil, false
	}
	return o.WarmupConcurrency, true
}

// HasWarmupConcurrency returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkload) HasWarmupConcurrency() bool {
	return o != nil && o.WarmupConcurrency != nil
}

// SetWarmupConcurrency gets a reference to the given int64 and assigns it to the WarmupConcurrency field.
func (o *GpuBenchmarkWorkload) SetWarmupConcurrency(v int64) {
	o.WarmupConcurrency = &v
}

// GetWarmupRequestCount returns the WarmupRequestCount field value.
func (o *GpuBenchmarkWorkload) GetWarmupRequestCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.WarmupRequestCount
}

// GetWarmupRequestCountOk returns a tuple with the WarmupRequestCount field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkload) GetWarmupRequestCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WarmupRequestCount, true
}

// SetWarmupRequestCount sets field value.
func (o *GpuBenchmarkWorkload) SetWarmupRequestCount(v int64) {
	o.WarmupRequestCount = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkWorkload) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["concurrency"] = o.Concurrency
	if o.Dataset != nil {
		toSerialize["dataset"] = o.Dataset
	}
	if o.DatasetEntries != nil {
		toSerialize["dataset_entries"] = o.DatasetEntries
	}
	if o.ForceMinTokens != nil {
		toSerialize["force_min_tokens"] = o.ForceMinTokens
	}
	toSerialize["input_tokens"] = o.InputTokens
	toSerialize["output_tokens"] = o.OutputTokens
	if o.RandomSeed != nil {
		toSerialize["random_seed"] = o.RandomSeed
	}
	toSerialize["request_count"] = o.RequestCount
	if o.Scenario != nil {
		toSerialize["scenario"] = o.Scenario
	}
	if o.Turns != nil {
		toSerialize["turns"] = o.Turns
	}
	if o.WarmupConcurrency != nil {
		toSerialize["warmup_concurrency"] = o.WarmupConcurrency
	}
	toSerialize["warmup_request_count"] = o.WarmupRequestCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkWorkload) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Concurrency        *int64                       `json:"concurrency"`
		Dataset            *GpuBenchmarkWorkloadDataset `json:"dataset,omitempty"`
		DatasetEntries     *int64                       `json:"dataset_entries,omitempty"`
		ForceMinTokens     *bool                        `json:"force_min_tokens,omitempty"`
		InputTokens        *GpuBenchmarkDistribution    `json:"input_tokens"`
		OutputTokens       *GpuBenchmarkDistribution    `json:"output_tokens"`
		RandomSeed         *int64                       `json:"random_seed,omitempty"`
		RequestCount       *int64                       `json:"request_count"`
		Scenario           *GpuBenchmarkScenario        `json:"scenario,omitempty"`
		Turns              *GpuBenchmarkDistribution    `json:"turns,omitempty"`
		WarmupConcurrency  *int64                       `json:"warmup_concurrency,omitempty"`
		WarmupRequestCount *int64                       `json:"warmup_request_count"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Concurrency == nil {
		return fmt.Errorf("required field concurrency missing")
	}
	if all.InputTokens == nil {
		return fmt.Errorf("required field input_tokens missing")
	}
	if all.OutputTokens == nil {
		return fmt.Errorf("required field output_tokens missing")
	}
	if all.RequestCount == nil {
		return fmt.Errorf("required field request_count missing")
	}
	if all.WarmupRequestCount == nil {
		return fmt.Errorf("required field warmup_request_count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"concurrency", "dataset", "dataset_entries", "force_min_tokens", "input_tokens", "output_tokens", "random_seed", "request_count", "scenario", "turns", "warmup_concurrency", "warmup_request_count"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Concurrency = *all.Concurrency
	if all.Dataset != nil && all.Dataset.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Dataset = all.Dataset
	o.DatasetEntries = all.DatasetEntries
	o.ForceMinTokens = all.ForceMinTokens
	if all.InputTokens.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.InputTokens = *all.InputTokens
	if all.OutputTokens.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OutputTokens = *all.OutputTokens
	o.RandomSeed = all.RandomSeed
	o.RequestCount = *all.RequestCount
	if all.Scenario != nil && all.Scenario.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Scenario = all.Scenario
	if all.Turns != nil && all.Turns.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Turns = all.Turns
	o.WarmupConcurrency = all.WarmupConcurrency
	o.WarmupRequestCount = *all.WarmupRequestCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
