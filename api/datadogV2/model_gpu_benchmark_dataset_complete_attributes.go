// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetCompleteAttributes Attributes to complete a benchmark dataset upload with.
type GpuBenchmarkDatasetCompleteAttributes struct {
	// The number of parts of the dataset, from 1 to 16.
	// Every part from 1 to this number must be uploaded.
	PartCount int64 `json:"part_count"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDatasetCompleteAttributes instantiates a new GpuBenchmarkDatasetCompleteAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetCompleteAttributes(partCount int64) *GpuBenchmarkDatasetCompleteAttributes {
	this := GpuBenchmarkDatasetCompleteAttributes{}
	this.PartCount = partCount
	return &this
}

// NewGpuBenchmarkDatasetCompleteAttributesWithDefaults instantiates a new GpuBenchmarkDatasetCompleteAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetCompleteAttributesWithDefaults() *GpuBenchmarkDatasetCompleteAttributes {
	this := GpuBenchmarkDatasetCompleteAttributes{}
	return &this
}

// GetPartCount returns the PartCount field value.
func (o *GpuBenchmarkDatasetCompleteAttributes) GetPartCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.PartCount
}

// GetPartCountOk returns a tuple with the PartCount field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetCompleteAttributes) GetPartCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PartCount, true
}

// SetPartCount sets field value.
func (o *GpuBenchmarkDatasetCompleteAttributes) SetPartCount(v int64) {
	o.PartCount = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetCompleteAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["part_count"] = o.PartCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetCompleteAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		PartCount *int64 `json:"part_count"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.PartCount == nil {
		return fmt.Errorf("required field part_count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"part_count"})
	} else {
		return err
	}
	o.PartCount = *all.PartCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
