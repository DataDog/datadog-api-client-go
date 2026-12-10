// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConnectionTestCreateAttributes The endpoint to test, as a benchmark would define it. The benchmark need not exist.
type GpuBenchmarkConnectionTestCreateAttributes struct {
	// The OpenAI-compatible chat completions endpoint to benchmark.
	Endpoint GpuBenchmarkEndpointInput `json:"endpoint"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkConnectionTestCreateAttributes instantiates a new GpuBenchmarkConnectionTestCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkConnectionTestCreateAttributes(endpoint GpuBenchmarkEndpointInput) *GpuBenchmarkConnectionTestCreateAttributes {
	this := GpuBenchmarkConnectionTestCreateAttributes{}
	this.Endpoint = endpoint
	return &this
}

// NewGpuBenchmarkConnectionTestCreateAttributesWithDefaults instantiates a new GpuBenchmarkConnectionTestCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkConnectionTestCreateAttributesWithDefaults() *GpuBenchmarkConnectionTestCreateAttributes {
	this := GpuBenchmarkConnectionTestCreateAttributes{}
	return &this
}

// GetEndpoint returns the Endpoint field value.
func (o *GpuBenchmarkConnectionTestCreateAttributes) GetEndpoint() GpuBenchmarkEndpointInput {
	if o == nil {
		var ret GpuBenchmarkEndpointInput
		return ret
	}
	return o.Endpoint
}

// GetEndpointOk returns a tuple with the Endpoint field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestCreateAttributes) GetEndpointOk() (*GpuBenchmarkEndpointInput, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Endpoint, true
}

// SetEndpoint sets field value.
func (o *GpuBenchmarkConnectionTestCreateAttributes) SetEndpoint(v GpuBenchmarkEndpointInput) {
	o.Endpoint = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkConnectionTestCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["endpoint"] = o.Endpoint

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkConnectionTestCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Endpoint *GpuBenchmarkEndpointInput `json:"endpoint"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Endpoint == nil {
		return fmt.Errorf("required field endpoint missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"endpoint"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Endpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Endpoint = *all.Endpoint

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
