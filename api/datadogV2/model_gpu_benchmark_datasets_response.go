// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetsResponse Response with a list of benchmark datasets.
type GpuBenchmarkDatasetsResponse struct {
	// A list of benchmark datasets.
	Data []GpuBenchmarkDataset `json:"data"`
	// Metadata of a list of benchmark datasets.
	Meta GpuBenchmarkDatasetsResponseMeta `json:"meta"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDatasetsResponse instantiates a new GpuBenchmarkDatasetsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetsResponse(data []GpuBenchmarkDataset, meta GpuBenchmarkDatasetsResponseMeta) *GpuBenchmarkDatasetsResponse {
	this := GpuBenchmarkDatasetsResponse{}
	this.Data = data
	this.Meta = meta
	return &this
}

// NewGpuBenchmarkDatasetsResponseWithDefaults instantiates a new GpuBenchmarkDatasetsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetsResponseWithDefaults() *GpuBenchmarkDatasetsResponse {
	this := GpuBenchmarkDatasetsResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *GpuBenchmarkDatasetsResponse) GetData() []GpuBenchmarkDataset {
	if o == nil {
		var ret []GpuBenchmarkDataset
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetsResponse) GetDataOk() (*[]GpuBenchmarkDataset, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *GpuBenchmarkDatasetsResponse) SetData(v []GpuBenchmarkDataset) {
	o.Data = v
}

// GetMeta returns the Meta field value.
func (o *GpuBenchmarkDatasetsResponse) GetMeta() GpuBenchmarkDatasetsResponseMeta {
	if o == nil {
		var ret GpuBenchmarkDatasetsResponseMeta
		return ret
	}
	return o.Meta
}

// GetMetaOk returns a tuple with the Meta field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetsResponse) GetMetaOk() (*GpuBenchmarkDatasetsResponseMeta, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Meta, true
}

// SetMeta sets field value.
func (o *GpuBenchmarkDatasetsResponse) SetMeta(v GpuBenchmarkDatasetsResponseMeta) {
	o.Meta = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	toSerialize["meta"] = o.Meta

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *[]GpuBenchmarkDataset            `json:"data"`
		Meta *GpuBenchmarkDatasetsResponseMeta `json:"meta"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	if all.Meta == nil {
		return fmt.Errorf("required field meta missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "meta"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Data = *all.Data
	if all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = *all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
