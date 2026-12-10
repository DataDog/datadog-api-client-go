// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetPartAttributes Attributes of an uploaded benchmark dataset part.
type GpuBenchmarkDatasetPartAttributes struct {
	// The ID of the dataset the part belongs to.
	DatasetId string `json:"dataset_id"`
	// The encoding of an uploaded part, `gzip` when the part was sent gzipped, `identity` otherwise.
	Encoding GpuBenchmarkDatasetPartEncoding `json:"encoding"`
	// Whether the records of the part have timestamps.
	HasTimestamps bool `json:"has_timestamps"`
	// The part number.
	Part int64 `json:"part"`
	// The number of records of the part.
	RecordCount int64 `json:"record_count"`
	// The size of the part in bytes.
	SizeBytes int64 `json:"size_bytes"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDatasetPartAttributes instantiates a new GpuBenchmarkDatasetPartAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetPartAttributes(datasetId string, encoding GpuBenchmarkDatasetPartEncoding, hasTimestamps bool, part int64, recordCount int64, sizeBytes int64) *GpuBenchmarkDatasetPartAttributes {
	this := GpuBenchmarkDatasetPartAttributes{}
	this.DatasetId = datasetId
	this.Encoding = encoding
	this.HasTimestamps = hasTimestamps
	this.Part = part
	this.RecordCount = recordCount
	this.SizeBytes = sizeBytes
	return &this
}

// NewGpuBenchmarkDatasetPartAttributesWithDefaults instantiates a new GpuBenchmarkDatasetPartAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetPartAttributesWithDefaults() *GpuBenchmarkDatasetPartAttributes {
	this := GpuBenchmarkDatasetPartAttributes{}
	return &this
}

// GetDatasetId returns the DatasetId field value.
func (o *GpuBenchmarkDatasetPartAttributes) GetDatasetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DatasetId
}

// GetDatasetIdOk returns a tuple with the DatasetId field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartAttributes) GetDatasetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DatasetId, true
}

// SetDatasetId sets field value.
func (o *GpuBenchmarkDatasetPartAttributes) SetDatasetId(v string) {
	o.DatasetId = v
}

// GetEncoding returns the Encoding field value.
func (o *GpuBenchmarkDatasetPartAttributes) GetEncoding() GpuBenchmarkDatasetPartEncoding {
	if o == nil {
		var ret GpuBenchmarkDatasetPartEncoding
		return ret
	}
	return o.Encoding
}

// GetEncodingOk returns a tuple with the Encoding field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartAttributes) GetEncodingOk() (*GpuBenchmarkDatasetPartEncoding, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Encoding, true
}

// SetEncoding sets field value.
func (o *GpuBenchmarkDatasetPartAttributes) SetEncoding(v GpuBenchmarkDatasetPartEncoding) {
	o.Encoding = v
}

// GetHasTimestamps returns the HasTimestamps field value.
func (o *GpuBenchmarkDatasetPartAttributes) GetHasTimestamps() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.HasTimestamps
}

// GetHasTimestampsOk returns a tuple with the HasTimestamps field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartAttributes) GetHasTimestampsOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HasTimestamps, true
}

// SetHasTimestamps sets field value.
func (o *GpuBenchmarkDatasetPartAttributes) SetHasTimestamps(v bool) {
	o.HasTimestamps = v
}

// GetPart returns the Part field value.
func (o *GpuBenchmarkDatasetPartAttributes) GetPart() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Part
}

// GetPartOk returns a tuple with the Part field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartAttributes) GetPartOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Part, true
}

// SetPart sets field value.
func (o *GpuBenchmarkDatasetPartAttributes) SetPart(v int64) {
	o.Part = v
}

// GetRecordCount returns the RecordCount field value.
func (o *GpuBenchmarkDatasetPartAttributes) GetRecordCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RecordCount
}

// GetRecordCountOk returns a tuple with the RecordCount field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartAttributes) GetRecordCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RecordCount, true
}

// SetRecordCount sets field value.
func (o *GpuBenchmarkDatasetPartAttributes) SetRecordCount(v int64) {
	o.RecordCount = v
}

// GetSizeBytes returns the SizeBytes field value.
func (o *GpuBenchmarkDatasetPartAttributes) GetSizeBytes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.SizeBytes
}

// GetSizeBytesOk returns a tuple with the SizeBytes field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetPartAttributes) GetSizeBytesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SizeBytes, true
}

// SetSizeBytes sets field value.
func (o *GpuBenchmarkDatasetPartAttributes) SetSizeBytes(v int64) {
	o.SizeBytes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetPartAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["dataset_id"] = o.DatasetId
	toSerialize["encoding"] = o.Encoding
	toSerialize["has_timestamps"] = o.HasTimestamps
	toSerialize["part"] = o.Part
	toSerialize["record_count"] = o.RecordCount
	toSerialize["size_bytes"] = o.SizeBytes

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetPartAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DatasetId     *string                          `json:"dataset_id"`
		Encoding      *GpuBenchmarkDatasetPartEncoding `json:"encoding"`
		HasTimestamps *bool                            `json:"has_timestamps"`
		Part          *int64                           `json:"part"`
		RecordCount   *int64                           `json:"record_count"`
		SizeBytes     *int64                           `json:"size_bytes"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DatasetId == nil {
		return fmt.Errorf("required field dataset_id missing")
	}
	if all.Encoding == nil {
		return fmt.Errorf("required field encoding missing")
	}
	if all.HasTimestamps == nil {
		return fmt.Errorf("required field has_timestamps missing")
	}
	if all.Part == nil {
		return fmt.Errorf("required field part missing")
	}
	if all.RecordCount == nil {
		return fmt.Errorf("required field record_count missing")
	}
	if all.SizeBytes == nil {
		return fmt.Errorf("required field size_bytes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dataset_id", "encoding", "has_timestamps", "part", "record_count", "size_bytes"})
	} else {
		return err
	}

	hasInvalidField := false
	o.DatasetId = *all.DatasetId
	if !all.Encoding.IsValid() {
		hasInvalidField = true
	} else {
		o.Encoding = *all.Encoding
	}
	o.HasTimestamps = *all.HasTimestamps
	o.Part = *all.Part
	o.RecordCount = *all.RecordCount
	o.SizeBytes = *all.SizeBytes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
