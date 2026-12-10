// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDeploymentConfig How the run's deployment was configured, read from your Datadog data when the run started and when it ended. A phase is omitted until it is captured. Only returned when getting a single run.
type GpuBenchmarkDeploymentConfig struct {
	// The deployment's configuration at one phase of the run.
	End *GpuBenchmarkConfigCapture `json:"end,omitempty"`
	// The deployment's configuration at one phase of the run.
	Start *GpuBenchmarkConfigCapture `json:"start,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDeploymentConfig instantiates a new GpuBenchmarkDeploymentConfig object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDeploymentConfig() *GpuBenchmarkDeploymentConfig {
	this := GpuBenchmarkDeploymentConfig{}
	return &this
}

// NewGpuBenchmarkDeploymentConfigWithDefaults instantiates a new GpuBenchmarkDeploymentConfig object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDeploymentConfigWithDefaults() *GpuBenchmarkDeploymentConfig {
	this := GpuBenchmarkDeploymentConfig{}
	return &this
}

// GetEnd returns the End field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentConfig) GetEnd() GpuBenchmarkConfigCapture {
	if o == nil || o.End == nil {
		var ret GpuBenchmarkConfigCapture
		return ret
	}
	return *o.End
}

// GetEndOk returns a tuple with the End field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentConfig) GetEndOk() (*GpuBenchmarkConfigCapture, bool) {
	if o == nil || o.End == nil {
		return nil, false
	}
	return o.End, true
}

// HasEnd returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentConfig) HasEnd() bool {
	return o != nil && o.End != nil
}

// SetEnd gets a reference to the given GpuBenchmarkConfigCapture and assigns it to the End field.
func (o *GpuBenchmarkDeploymentConfig) SetEnd(v GpuBenchmarkConfigCapture) {
	o.End = &v
}

// GetStart returns the Start field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentConfig) GetStart() GpuBenchmarkConfigCapture {
	if o == nil || o.Start == nil {
		var ret GpuBenchmarkConfigCapture
		return ret
	}
	return *o.Start
}

// GetStartOk returns a tuple with the Start field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentConfig) GetStartOk() (*GpuBenchmarkConfigCapture, bool) {
	if o == nil || o.Start == nil {
		return nil, false
	}
	return o.Start, true
}

// HasStart returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentConfig) HasStart() bool {
	return o != nil && o.Start != nil
}

// SetStart gets a reference to the given GpuBenchmarkConfigCapture and assigns it to the Start field.
func (o *GpuBenchmarkDeploymentConfig) SetStart(v GpuBenchmarkConfigCapture) {
	o.Start = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDeploymentConfig) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.End != nil {
		toSerialize["end"] = o.End
	}
	if o.Start != nil {
		toSerialize["start"] = o.Start
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDeploymentConfig) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		End   *GpuBenchmarkConfigCapture `json:"end,omitempty"`
		Start *GpuBenchmarkConfigCapture `json:"start,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"end", "start"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.End != nil && all.End.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.End = all.End
	if all.Start != nil && all.Start.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Start = all.Start

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
