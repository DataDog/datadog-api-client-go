// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDatasetVolume Where a dataset is in its cluster: a file (Mooncake traces) or a directory of
// per-trace JSON files (Weka traces) on a PersistentVolumeClaim of the cluster's
// benchmark namespace, `datadog-gpu-benchmark`. Runs mount it read-only; Datadog never
// reads it, so its records are only checked when a run loads them. Required for a
// dataset in a cluster, and not allowed otherwise.
type GpuBenchmarkDatasetVolume struct {
	// The name of the PersistentVolumeClaim, a DNS-1123 subdomain. The `datadog-gpu-benchmark` Helm chart creates `datadog-gpu-benchmark-datasets` with `datasetVolume.enabled`.
	ClaimName string `json:"claim_name"`
	// The path of the dataset, relative to the volume's root, already clean and without `..` segments.
	Path string `json:"path"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDatasetVolume instantiates a new GpuBenchmarkDatasetVolume object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDatasetVolume(claimName string, path string) *GpuBenchmarkDatasetVolume {
	this := GpuBenchmarkDatasetVolume{}
	this.ClaimName = claimName
	this.Path = path
	return &this
}

// NewGpuBenchmarkDatasetVolumeWithDefaults instantiates a new GpuBenchmarkDatasetVolume object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDatasetVolumeWithDefaults() *GpuBenchmarkDatasetVolume {
	this := GpuBenchmarkDatasetVolume{}
	return &this
}

// GetClaimName returns the ClaimName field value.
func (o *GpuBenchmarkDatasetVolume) GetClaimName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ClaimName
}

// GetClaimNameOk returns a tuple with the ClaimName field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetVolume) GetClaimNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClaimName, true
}

// SetClaimName sets field value.
func (o *GpuBenchmarkDatasetVolume) SetClaimName(v string) {
	o.ClaimName = v
}

// GetPath returns the Path field value.
func (o *GpuBenchmarkDatasetVolume) GetPath() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Path
}

// GetPathOk returns a tuple with the Path field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDatasetVolume) GetPathOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Path, true
}

// SetPath sets field value.
func (o *GpuBenchmarkDatasetVolume) SetPath(v string) {
	o.Path = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDatasetVolume) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["claim_name"] = o.ClaimName
	toSerialize["path"] = o.Path

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDatasetVolume) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ClaimName *string `json:"claim_name"`
		Path      *string `json:"path"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ClaimName == nil {
		return fmt.Errorf("required field claim_name missing")
	}
	if all.Path == nil {
		return fmt.Errorf("required field path missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"claim_name", "path"})
	} else {
		return err
	}
	o.ClaimName = *all.ClaimName
	o.Path = *all.Path

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
