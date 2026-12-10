// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	_io "io"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetPartUploadRequest The multipart body of a part upload.
type GpuBenchmarkDatasetPartUploadRequest struct {
	// The part, as JSONL records, optionally gzipped, ending with a newline.
	File _io.Reader `json:"file"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDatasetPartUploadRequest instantiates a new GpuBenchmarkDatasetPartUploadRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetPartUploadRequest(file _io.Reader) *GpuBenchmarkDatasetPartUploadRequest {
	this := GpuBenchmarkDatasetPartUploadRequest{}
	this.File = file
	return &this
}

// NewGpuBenchmarkDatasetPartUploadRequestWithDefaults instantiates a new GpuBenchmarkDatasetPartUploadRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetPartUploadRequestWithDefaults() *GpuBenchmarkDatasetPartUploadRequest {
	this := GpuBenchmarkDatasetPartUploadRequest{}
	return &this
}

// GetFile returns the File field value.
func (o *GpuBenchmarkDatasetPartUploadRequest) GetFile() _io.Reader {
	if o == nil {
		var ret _io.Reader
		return ret
	}
	return o.File
}

// GetFileOk returns a tuple with the File field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartUploadRequest) GetFileOk() (*_io.Reader, bool) {
	if o == nil {
		return nil, false
	}
	return &o.File, true
}

// SetFile sets field value.
func (o *GpuBenchmarkDatasetPartUploadRequest) SetFile(v _io.Reader) {
	o.File = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetPartUploadRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["file"] = o.File

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetPartUploadRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		File *_io.Reader `json:"file"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.File == nil {
		return fmt.Errorf("required field file missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"file"})
	} else {
		return err
	}
	o.File = *all.File

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
