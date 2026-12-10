// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetAttributes Attributes of a benchmark dataset. Its content is never returned.
type GpuBenchmarkDatasetAttributes struct {
	// When the upload of the dataset completed. Set once the dataset is ready.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// When the dataset was created.
	CreatedAt time.Time `json:"created_at"`
	// The UUID of the user who created the dataset.
	CreatedBy string `json:"created_by"`
	// The format of the records of a benchmark dataset.
	Format GpuBenchmarkDatasetFormat `json:"format"`
	// Whether the records of the dataset have timestamps, which `timestamps` replay needs. Computed from the records of an uploaded dataset; declared for a dataset in a cluster, and always true for Weka traces.
	HasTimestamps bool `json:"has_timestamps"`
	// Where runs execute. Part of the run definition.
	Location *GpuBenchmarkLocation `json:"location,omitempty"`
	// The name of the dataset.
	Name string `json:"name"`
	// The number of parts of the dataset. Set once an uploaded dataset is ready. Not set for a dataset in a cluster.
	PartCount *int64 `json:"part_count,omitempty"`
	// The number of records of the dataset. Set once an uploaded dataset is ready. 0 for a dataset in a cluster, which Datadog never reads.
	RecordCount int64 `json:"record_count"`
	// The size of the dataset in bytes. Set once an uploaded dataset is ready. 0 for a dataset in a cluster, which Datadog never reads.
	SizeBytes int64 `json:"size_bytes"`
	// The status of a benchmark dataset, `uploading` until its upload completes, then `ready`. A dataset in a cluster has nothing to upload, and is `ready` once created.
	Status GpuBenchmarkDatasetStatus `json:"status"`
	// When the dataset was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Where a dataset is in its cluster: a file (Mooncake traces) or a directory of
	// per-trace JSON files (Weka traces) on a PersistentVolumeClaim of the cluster's
	// benchmark namespace, `datadog-gpu-benchmark`. Runs mount it read-only; Datadog never
	// reads it, so its records are only checked when a run loads them. Required for a
	// dataset in a cluster, and not allowed otherwise.
	Volume *GpuBenchmarkDatasetVolume `json:"volume,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDatasetAttributes instantiates a new GpuBenchmarkDatasetAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetAttributes(createdAt time.Time, createdBy string, format GpuBenchmarkDatasetFormat, hasTimestamps bool, name string, recordCount int64, sizeBytes int64, status GpuBenchmarkDatasetStatus, updatedAt time.Time) *GpuBenchmarkDatasetAttributes {
	this := GpuBenchmarkDatasetAttributes{}
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.Format = format
	this.HasTimestamps = hasTimestamps
	this.Name = name
	this.RecordCount = recordCount
	this.SizeBytes = sizeBytes
	this.Status = status
	this.UpdatedAt = updatedAt
	return &this
}

// NewGpuBenchmarkDatasetAttributesWithDefaults instantiates a new GpuBenchmarkDatasetAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetAttributesWithDefaults() *GpuBenchmarkDatasetAttributes {
	this := GpuBenchmarkDatasetAttributes{}
	return &this
}

// GetCompletedAt returns the CompletedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetAttributes) GetCompletedAt() time.Time {
	if o == nil || o.CompletedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CompletedAt
}

// GetCompletedAtOk returns a tuple with the CompletedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetCompletedAtOk() (*time.Time, bool) {
	if o == nil || o.CompletedAt == nil {
		return nil, false
	}
	return o.CompletedAt, true
}

// HasCompletedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetAttributes) HasCompletedAt() bool {
	return o != nil && o.CompletedAt != nil
}

// SetCompletedAt gets a reference to the given time.Time and assigns it to the CompletedAt field.
func (o *GpuBenchmarkDatasetAttributes) SetCompletedAt(v time.Time) {
	o.CompletedAt = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *GpuBenchmarkDatasetAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *GpuBenchmarkDatasetAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetFormat returns the Format field value.
func (o *GpuBenchmarkDatasetAttributes) GetFormat() GpuBenchmarkDatasetFormat {
	if o == nil {
		var ret GpuBenchmarkDatasetFormat
		return ret
	}
	return o.Format
}

// GetFormatOk returns a tuple with the Format field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetFormatOk() (*GpuBenchmarkDatasetFormat, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Format, true
}

// SetFormat sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetFormat(v GpuBenchmarkDatasetFormat) {
	o.Format = v
}

// GetHasTimestamps returns the HasTimestamps field value.
func (o *GpuBenchmarkDatasetAttributes) GetHasTimestamps() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.HasTimestamps
}

// GetHasTimestampsOk returns a tuple with the HasTimestamps field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetHasTimestampsOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HasTimestamps, true
}

// SetHasTimestamps sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetHasTimestamps(v bool) {
	o.HasTimestamps = v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetAttributes) GetLocation() GpuBenchmarkLocation {
	if o == nil || o.Location == nil {
		var ret GpuBenchmarkLocation
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetLocationOk() (*GpuBenchmarkLocation, bool) {
	if o == nil || o.Location == nil {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetAttributes) HasLocation() bool {
	return o != nil && o.Location != nil
}

// SetLocation gets a reference to the given GpuBenchmarkLocation and assigns it to the Location field.
func (o *GpuBenchmarkDatasetAttributes) SetLocation(v GpuBenchmarkLocation) {
	o.Location = &v
}

// GetName returns the Name field value.
func (o *GpuBenchmarkDatasetAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetName(v string) {
	o.Name = v
}

// GetPartCount returns the PartCount field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetAttributes) GetPartCount() int64 {
	if o == nil || o.PartCount == nil {
		var ret int64
		return ret
	}
	return *o.PartCount
}

// GetPartCountOk returns a tuple with the PartCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetPartCountOk() (*int64, bool) {
	if o == nil || o.PartCount == nil {
		return nil, false
	}
	return o.PartCount, true
}

// HasPartCount returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetAttributes) HasPartCount() bool {
	return o != nil && o.PartCount != nil
}

// SetPartCount gets a reference to the given int64 and assigns it to the PartCount field.
func (o *GpuBenchmarkDatasetAttributes) SetPartCount(v int64) {
	o.PartCount = &v
}

// GetRecordCount returns the RecordCount field value.
func (o *GpuBenchmarkDatasetAttributes) GetRecordCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RecordCount
}

// GetRecordCountOk returns a tuple with the RecordCount field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetRecordCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RecordCount, true
}

// SetRecordCount sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetRecordCount(v int64) {
	o.RecordCount = v
}

// GetSizeBytes returns the SizeBytes field value.
func (o *GpuBenchmarkDatasetAttributes) GetSizeBytes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.SizeBytes
}

// GetSizeBytesOk returns a tuple with the SizeBytes field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetSizeBytesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SizeBytes, true
}

// SetSizeBytes sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetSizeBytes(v int64) {
	o.SizeBytes = v
}

// GetStatus returns the Status field value.
func (o *GpuBenchmarkDatasetAttributes) GetStatus() GpuBenchmarkDatasetStatus {
	if o == nil {
		var ret GpuBenchmarkDatasetStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetStatusOk() (*GpuBenchmarkDatasetStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetStatus(v GpuBenchmarkDatasetStatus) {
	o.Status = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *GpuBenchmarkDatasetAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *GpuBenchmarkDatasetAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetAttributes) GetVolume() GpuBenchmarkDatasetVolume {
	if o == nil || o.Volume == nil {
		var ret GpuBenchmarkDatasetVolume
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetAttributes) GetVolumeOk() (*GpuBenchmarkDatasetVolume, bool) {
	if o == nil || o.Volume == nil {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetAttributes) HasVolume() bool {
	return o != nil && o.Volume != nil
}

// SetVolume gets a reference to the given GpuBenchmarkDatasetVolume and assigns it to the Volume field.
func (o *GpuBenchmarkDatasetAttributes) SetVolume(v GpuBenchmarkDatasetVolume) {
	o.Volume = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CompletedAt != nil {
		if o.CompletedAt.Nanosecond() == 0 {
			toSerialize["completed_at"] = o.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["completed_at"] = o.CompletedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["format"] = o.Format
	toSerialize["has_timestamps"] = o.HasTimestamps
	if o.Location != nil {
		toSerialize["location"] = o.Location
	}
	toSerialize["name"] = o.Name
	if o.PartCount != nil {
		toSerialize["part_count"] = o.PartCount
	}
	toSerialize["record_count"] = o.RecordCount
	toSerialize["size_bytes"] = o.SizeBytes
	toSerialize["status"] = o.Status
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.Volume != nil {
		toSerialize["volume"] = o.Volume
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CompletedAt   *time.Time                 `json:"completed_at,omitempty"`
		CreatedAt     *time.Time                 `json:"created_at"`
		CreatedBy     *string                    `json:"created_by"`
		Format        *GpuBenchmarkDatasetFormat `json:"format"`
		HasTimestamps *bool                      `json:"has_timestamps"`
		Location      *GpuBenchmarkLocation      `json:"location,omitempty"`
		Name          *string                    `json:"name"`
		PartCount     *int64                     `json:"part_count,omitempty"`
		RecordCount   *int64                     `json:"record_count"`
		SizeBytes     *int64                     `json:"size_bytes"`
		Status        *GpuBenchmarkDatasetStatus `json:"status"`
		UpdatedAt     *time.Time                 `json:"updated_at"`
		Volume        *GpuBenchmarkDatasetVolume `json:"volume,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.Format == nil {
		return fmt.Errorf("required field format missing")
	}
	if all.HasTimestamps == nil {
		return fmt.Errorf("required field has_timestamps missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.RecordCount == nil {
		return fmt.Errorf("required field record_count missing")
	}
	if all.SizeBytes == nil {
		return fmt.Errorf("required field size_bytes missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"completed_at", "created_at", "created_by", "format", "has_timestamps", "location", "name", "part_count", "record_count", "size_bytes", "status", "updated_at", "volume"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CompletedAt = all.CompletedAt
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	if !all.Format.IsValid() {
		hasInvalidField = true
	} else {
		o.Format = *all.Format
	}
	o.HasTimestamps = *all.HasTimestamps
	if all.Location != nil && all.Location.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Location = all.Location
	o.Name = *all.Name
	o.PartCount = all.PartCount
	o.RecordCount = *all.RecordCount
	o.SizeBytes = *all.SizeBytes
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.UpdatedAt = *all.UpdatedAt
	if all.Volume != nil && all.Volume.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Volume = all.Volume

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
