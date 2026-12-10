// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDeployment The model deployment behind the endpoint, as GPU Monitoring identifies it. Runs record it, so runs of different benchmarks can be compared by deployment. Not part of the run definition.
type GpuBenchmarkDeployment struct {
	// Datacenter of the deployment.
	Datacenter *string `json:"datacenter,omitempty"`
	// Environment of the deployment.
	Env *string `json:"env,omitempty"`
	// Value of the tag that names the deployment.
	Name string `json:"name"`
	// Kubernetes namespace of the deployment.
	Namespace *string `json:"namespace,omitempty"`
	// The metrics a model deployment is read from.
	Source GpuBenchmarkDeploymentSource `json:"source"`
	// The tag that names a model deployment.
	TagKey GpuBenchmarkDeploymentTagKey `json:"tag_key"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDeployment instantiates a new GpuBenchmarkDeployment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDeployment(name string, source GpuBenchmarkDeploymentSource, tagKey GpuBenchmarkDeploymentTagKey) *GpuBenchmarkDeployment {
	this := GpuBenchmarkDeployment{}
	this.Name = name
	this.Source = source
	this.TagKey = tagKey
	return &this
}

// NewGpuBenchmarkDeploymentWithDefaults instantiates a new GpuBenchmarkDeployment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDeploymentWithDefaults() *GpuBenchmarkDeployment {
	this := GpuBenchmarkDeployment{}
	return &this
}

// GetDatacenter returns the Datacenter field value if set, zero value otherwise.
func (o *GpuBenchmarkDeployment) GetDatacenter() string {
	if o == nil || o.Datacenter == nil {
		var ret string
		return ret
	}
	return *o.Datacenter
}

// GetDatacenterOk returns a tuple with the Datacenter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeployment) GetDatacenterOk() (*string, bool) {
	if o == nil || o.Datacenter == nil {
		return nil, false
	}
	return o.Datacenter, true
}

// HasDatacenter returns a boolean if a field has been set.
func (o *GpuBenchmarkDeployment) HasDatacenter() bool {
	return o != nil && o.Datacenter != nil
}

// SetDatacenter gets a reference to the given string and assigns it to the Datacenter field.
func (o *GpuBenchmarkDeployment) SetDatacenter(v string) {
	o.Datacenter = &v
}

// GetEnv returns the Env field value if set, zero value otherwise.
func (o *GpuBenchmarkDeployment) GetEnv() string {
	if o == nil || o.Env == nil {
		var ret string
		return ret
	}
	return *o.Env
}

// GetEnvOk returns a tuple with the Env field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeployment) GetEnvOk() (*string, bool) {
	if o == nil || o.Env == nil {
		return nil, false
	}
	return o.Env, true
}

// HasEnv returns a boolean if a field has been set.
func (o *GpuBenchmarkDeployment) HasEnv() bool {
	return o != nil && o.Env != nil
}

// SetEnv gets a reference to the given string and assigns it to the Env field.
func (o *GpuBenchmarkDeployment) SetEnv(v string) {
	o.Env = &v
}

// GetName returns the Name field value.
func (o *GpuBenchmarkDeployment) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeployment) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkDeployment) SetName(v string) {
	o.Name = v
}

// GetNamespace returns the Namespace field value if set, zero value otherwise.
func (o *GpuBenchmarkDeployment) GetNamespace() string {
	if o == nil || o.Namespace == nil {
		var ret string
		return ret
	}
	return *o.Namespace
}

// GetNamespaceOk returns a tuple with the Namespace field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeployment) GetNamespaceOk() (*string, bool) {
	if o == nil || o.Namespace == nil {
		return nil, false
	}
	return o.Namespace, true
}

// HasNamespace returns a boolean if a field has been set.
func (o *GpuBenchmarkDeployment) HasNamespace() bool {
	return o != nil && o.Namespace != nil
}

// SetNamespace gets a reference to the given string and assigns it to the Namespace field.
func (o *GpuBenchmarkDeployment) SetNamespace(v string) {
	o.Namespace = &v
}

// GetSource returns the Source field value.
func (o *GpuBenchmarkDeployment) GetSource() GpuBenchmarkDeploymentSource {
	if o == nil {
		var ret GpuBenchmarkDeploymentSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeployment) GetSourceOk() (*GpuBenchmarkDeploymentSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *GpuBenchmarkDeployment) SetSource(v GpuBenchmarkDeploymentSource) {
	o.Source = v
}

// GetTagKey returns the TagKey field value.
func (o *GpuBenchmarkDeployment) GetTagKey() GpuBenchmarkDeploymentTagKey {
	if o == nil {
		var ret GpuBenchmarkDeploymentTagKey
		return ret
	}
	return o.TagKey
}

// GetTagKeyOk returns a tuple with the TagKey field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeployment) GetTagKeyOk() (*GpuBenchmarkDeploymentTagKey, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TagKey, true
}

// SetTagKey sets field value.
func (o *GpuBenchmarkDeployment) SetTagKey(v GpuBenchmarkDeploymentTagKey) {
	o.TagKey = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDeployment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Datacenter != nil {
		toSerialize["datacenter"] = o.Datacenter
	}
	if o.Env != nil {
		toSerialize["env"] = o.Env
	}
	toSerialize["name"] = o.Name
	if o.Namespace != nil {
		toSerialize["namespace"] = o.Namespace
	}
	toSerialize["source"] = o.Source
	toSerialize["tag_key"] = o.TagKey

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDeployment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Datacenter *string                       `json:"datacenter,omitempty"`
		Env        *string                       `json:"env,omitempty"`
		Name       *string                       `json:"name"`
		Namespace  *string                       `json:"namespace,omitempty"`
		Source     *GpuBenchmarkDeploymentSource `json:"source"`
		TagKey     *GpuBenchmarkDeploymentTagKey `json:"tag_key"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.TagKey == nil {
		return fmt.Errorf("required field tag_key missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"datacenter", "env", "name", "namespace", "source", "tag_key"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Datacenter = all.Datacenter
	o.Env = all.Env
	o.Name = *all.Name
	o.Namespace = all.Namespace
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}
	if !all.TagKey.IsValid() {
		hasInvalidField = true
	} else {
		o.TagKey = *all.TagKey
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
