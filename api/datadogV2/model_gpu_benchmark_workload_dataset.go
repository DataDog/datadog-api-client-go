// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkWorkloadDataset A dataset of the organization, replayed instead of synthetic prompts: `input_tokens`,
// `output_tokens`, `turns` and `dataset_entries` keep their values but are ignored. Not
// allowed with a scenario. The dataset must be ready, and where the benchmark runs: an
// uploaded dataset for runs from Datadog, a dataset in the same cluster for runs in a
// cluster.
type GpuBenchmarkWorkloadDataset struct {
	// The ID of the dataset.
	DatasetId uuid.UUID `json:"dataset_id"`
	// The name of the dataset when the run started. Only returned on runs.
	Name *string `json:"name,omitempty"`
	// How a dataset is replayed: `concurrency` has `concurrency` users replay its sessions, honoring their recorded delays; `timestamps` sends each request at its recorded time, with `concurrency` as a cap and no warm-up, and needs a dataset whose records all have a timestamp.
	Replay *GpuBenchmarkDatasetReplay `json:"replay,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkWorkloadDataset instantiates a new GpuBenchmarkWorkloadDataset object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkWorkloadDataset(datasetId uuid.UUID) *GpuBenchmarkWorkloadDataset {
	this := GpuBenchmarkWorkloadDataset{}
	this.DatasetId = datasetId
	var replay GpuBenchmarkDatasetReplay = GPUBENCHMARKDATASETREPLAY_CONCURRENCY
	this.Replay = &replay
	return &this
}

// NewGpuBenchmarkWorkloadDatasetWithDefaults instantiates a new GpuBenchmarkWorkloadDataset object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkWorkloadDatasetWithDefaults() *GpuBenchmarkWorkloadDataset {
	this := GpuBenchmarkWorkloadDataset{}
	var replay GpuBenchmarkDatasetReplay = GPUBENCHMARKDATASETREPLAY_CONCURRENCY
	this.Replay = &replay
	return &this
}

// GetDatasetId returns the DatasetId field value.
func (o *GpuBenchmarkWorkloadDataset) GetDatasetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.DatasetId
}

// GetDatasetIdOk returns a tuple with the DatasetId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkloadDataset) GetDatasetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DatasetId, true
}

// SetDatasetId sets field value.
func (o *GpuBenchmarkWorkloadDataset) SetDatasetId(v uuid.UUID) {
	o.DatasetId = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkloadDataset) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkloadDataset) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkloadDataset) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *GpuBenchmarkWorkloadDataset) SetName(v string) {
	o.Name = &v
}

// GetReplay returns the Replay field value if set, zero value otherwise.
func (o *GpuBenchmarkWorkloadDataset) GetReplay() GpuBenchmarkDatasetReplay {
	if o == nil || o.Replay == nil {
		var ret GpuBenchmarkDatasetReplay
		return ret
	}
	return *o.Replay
}

// GetReplayOk returns a tuple with the Replay field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkWorkloadDataset) GetReplayOk() (*GpuBenchmarkDatasetReplay, bool) {
	if o == nil || o.Replay == nil {
		return nil, false
	}
	return o.Replay, true
}

// HasReplay returns a boolean if a field has been set.
func (o *GpuBenchmarkWorkloadDataset) HasReplay() bool {
	return o != nil && o.Replay != nil
}

// SetReplay gets a reference to the given GpuBenchmarkDatasetReplay and assigns it to the Replay field.
func (o *GpuBenchmarkWorkloadDataset) SetReplay(v GpuBenchmarkDatasetReplay) {
	o.Replay = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkWorkloadDataset) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["dataset_id"] = o.DatasetId
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Replay != nil {
		toSerialize["replay"] = o.Replay
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkWorkloadDataset) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DatasetId *uuid.UUID                 `json:"dataset_id"`
		Name      *string                    `json:"name,omitempty"`
		Replay    *GpuBenchmarkDatasetReplay `json:"replay,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DatasetId == nil {
		return fmt.Errorf("required field dataset_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dataset_id", "name", "replay"})
	} else {
		return err
	}

	hasInvalidField := false
	o.DatasetId = *all.DatasetId
	o.Name = all.Name
	if all.Replay != nil && !all.Replay.IsValid() {
		hasInvalidField = true
	} else {
		o.Replay = all.Replay
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
