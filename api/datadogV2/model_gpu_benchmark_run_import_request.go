// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	_io "io"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkRunImportRequest The multipart body of a run import.
type GpuBenchmarkRunImportRequest struct {
	// The run's AIPerf summary file, `profile_export_aiperf.json`, from AIPerf 0.13 or later. Required.
	File *_io.Reader `json:"file,omitempty"`
	// The UTC offset of the file's `start_time` and `end_time` when they have none, from `-12:00` to
	// `+14:00`. Times with an offset keep it. Defaults to UTC.
	UtcOffset *string `json:"utc_offset,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkRunImportRequest instantiates a new GpuBenchmarkRunImportRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkRunImportRequest() *GpuBenchmarkRunImportRequest {
	this := GpuBenchmarkRunImportRequest{}
	return &this
}

// NewGpuBenchmarkRunImportRequestWithDefaults instantiates a new GpuBenchmarkRunImportRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkRunImportRequestWithDefaults() *GpuBenchmarkRunImportRequest {
	this := GpuBenchmarkRunImportRequest{}
	return &this
}

// GetFile returns the File field value if set, zero value otherwise.
func (o *GpuBenchmarkRunImportRequest) GetFile() _io.Reader {
	if o == nil || o.File == nil {
		var ret _io.Reader
		return ret
	}
	return *o.File
}

// GetFileOk returns a tuple with the File field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunImportRequest) GetFileOk() (*_io.Reader, bool) {
	if o == nil || o.File == nil {
		return nil, false
	}
	return o.File, true
}

// HasFile returns a boolean if a field has been set.
func (o *GpuBenchmarkRunImportRequest) HasFile() bool {
	return o != nil && o.File != nil
}

// SetFile gets a reference to the given _io.Reader and assigns it to the File field.
func (o *GpuBenchmarkRunImportRequest) SetFile(v _io.Reader) {
	o.File = &v
}

// GetUtcOffset returns the UtcOffset field value if set, zero value otherwise.
func (o *GpuBenchmarkRunImportRequest) GetUtcOffset() string {
	if o == nil || o.UtcOffset == nil {
		var ret string
		return ret
	}
	return *o.UtcOffset
}

// GetUtcOffsetOk returns a tuple with the UtcOffset field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkRunImportRequest) GetUtcOffsetOk() (*string, bool) {
	if o == nil || o.UtcOffset == nil {
		return nil, false
	}
	return o.UtcOffset, true
}

// HasUtcOffset returns a boolean if a field has been set.
func (o *GpuBenchmarkRunImportRequest) HasUtcOffset() bool {
	return o != nil && o.UtcOffset != nil
}

// SetUtcOffset gets a reference to the given string and assigns it to the UtcOffset field.
func (o *GpuBenchmarkRunImportRequest) SetUtcOffset(v string) {
	o.UtcOffset = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkRunImportRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.File != nil {
		toSerialize["file"] = o.File
	}
	if o.UtcOffset != nil {
		toSerialize["utc_offset"] = o.UtcOffset
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkRunImportRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		File      *_io.Reader `json:"file,omitempty"`
		UtcOffset *string     `json:"utc_offset,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"file", "utc_offset"})
	} else {
		return err
	}
	o.File = all.File
	o.UtcOffset = all.UtcOffset

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
