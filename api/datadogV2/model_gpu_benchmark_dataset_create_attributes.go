// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetCreateAttributes Attributes to create a benchmark dataset with.
type GpuBenchmarkDatasetCreateAttributes struct {
	// The format of the records of a benchmark dataset.
	Format GpuBenchmarkDatasetFormat `json:"format"`
	// For a `mooncake_trace` dataset in a cluster, declares that every record has a timestamp, for `timestamps` replay. Weka traces always have them. Not allowed for an uploaded dataset, whose value is computed from its records.
	HasTimestamps *bool `json:"has_timestamps,omitempty"`
	// Where runs execute. Part of the run definition.
	Location *GpuBenchmarkLocation `json:"location,omitempty"`
	// The name of the dataset, from 1 to 200 characters.
	Name string `json:"name"`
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

// NewGpuBenchmarkDatasetCreateAttributes instantiates a new GpuBenchmarkDatasetCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetCreateAttributes(format GpuBenchmarkDatasetFormat, name string) *GpuBenchmarkDatasetCreateAttributes {
	this := GpuBenchmarkDatasetCreateAttributes{}
	this.Format = format
	this.Name = name
	return &this
}

// NewGpuBenchmarkDatasetCreateAttributesWithDefaults instantiates a new GpuBenchmarkDatasetCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetCreateAttributesWithDefaults() *GpuBenchmarkDatasetCreateAttributes {
	this := GpuBenchmarkDatasetCreateAttributes{}
	return &this
}

// GetFormat returns the Format field value.
func (o *GpuBenchmarkDatasetCreateAttributes) GetFormat() GpuBenchmarkDatasetFormat {
	if o == nil {
		var ret GpuBenchmarkDatasetFormat
		return ret
	}
	return o.Format
}

// GetFormatOk returns a tuple with the Format field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) GetFormatOk() (*GpuBenchmarkDatasetFormat, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Format, true
}

// SetFormat sets field value.
func (o *GpuBenchmarkDatasetCreateAttributes) SetFormat(v GpuBenchmarkDatasetFormat) {
	o.Format = v
}

// GetHasTimestamps returns the HasTimestamps field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetCreateAttributes) GetHasTimestamps() bool {
	if o == nil || o.HasTimestamps == nil {
		var ret bool
		return ret
	}
	return *o.HasTimestamps
}

// GetHasTimestampsOk returns a tuple with the HasTimestamps field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) GetHasTimestampsOk() (*bool, bool) {
	if o == nil || o.HasTimestamps == nil {
		return nil, false
	}
	return o.HasTimestamps, true
}

// HasHasTimestamps returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) HasHasTimestamps() bool {
	return o != nil && o.HasTimestamps != nil
}

// SetHasTimestamps gets a reference to the given bool and assigns it to the HasTimestamps field.
func (o *GpuBenchmarkDatasetCreateAttributes) SetHasTimestamps(v bool) {
	o.HasTimestamps = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetCreateAttributes) GetLocation() GpuBenchmarkLocation {
	if o == nil || o.Location == nil {
		var ret GpuBenchmarkLocation
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) GetLocationOk() (*GpuBenchmarkLocation, bool) {
	if o == nil || o.Location == nil {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) HasLocation() bool {
	return o != nil && o.Location != nil
}

// SetLocation gets a reference to the given GpuBenchmarkLocation and assigns it to the Location field.
func (o *GpuBenchmarkDatasetCreateAttributes) SetLocation(v GpuBenchmarkLocation) {
	o.Location = &v
}

// GetName returns the Name field value.
func (o *GpuBenchmarkDatasetCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkDatasetCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GpuBenchmarkDatasetCreateAttributes) GetVolume() GpuBenchmarkDatasetVolume {
	if o == nil || o.Volume == nil {
		var ret GpuBenchmarkDatasetVolume
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) GetVolumeOk() (*GpuBenchmarkDatasetVolume, bool) {
	if o == nil || o.Volume == nil {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GpuBenchmarkDatasetCreateAttributes) HasVolume() bool {
	return o != nil && o.Volume != nil
}

// SetVolume gets a reference to the given GpuBenchmarkDatasetVolume and assigns it to the Volume field.
func (o *GpuBenchmarkDatasetCreateAttributes) SetVolume(v GpuBenchmarkDatasetVolume) {
	o.Volume = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["format"] = o.Format
	if o.HasTimestamps != nil {
		toSerialize["has_timestamps"] = o.HasTimestamps
	}
	if o.Location != nil {
		toSerialize["location"] = o.Location
	}
	toSerialize["name"] = o.Name
	if o.Volume != nil {
		toSerialize["volume"] = o.Volume
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Format        *GpuBenchmarkDatasetFormat `json:"format"`
		HasTimestamps *bool                      `json:"has_timestamps,omitempty"`
		Location      *GpuBenchmarkLocation      `json:"location,omitempty"`
		Name          *string                    `json:"name"`
		Volume        *GpuBenchmarkDatasetVolume `json:"volume,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Format == nil {
		return fmt.Errorf("required field format missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"format", "has_timestamps", "location", "name", "volume"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Format.IsValid() {
		hasInvalidField = true
	} else {
		o.Format = *all.Format
	}
	o.HasTimestamps = all.HasTimestamps
	if all.Location != nil && all.Location.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Location = all.Location
	o.Name = *all.Name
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
