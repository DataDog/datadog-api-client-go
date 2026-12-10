// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDeploymentUpdate The model deployment to link the benchmark to, replaced whole. `{}` removes the link. Otherwise `source`, `tag_key` and `name` are required, as on creation.
type GpuBenchmarkDeploymentUpdate struct {
	// Datacenter of the deployment.
	Datacenter *string `json:"datacenter,omitempty"`
	// Environment of the deployment.
	Env *string `json:"env,omitempty"`
	// Value of the tag that names the deployment.
	Name *string `json:"name,omitempty"`
	// Kubernetes namespace of the deployment.
	Namespace *string `json:"namespace,omitempty"`
	// The metrics a model deployment is read from.
	Source *GpuBenchmarkDeploymentSource `json:"source,omitempty"`
	// The tag that names a model deployment.
	TagKey *GpuBenchmarkDeploymentTagKey `json:"tag_key,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDeploymentUpdate instantiates a new GpuBenchmarkDeploymentUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDeploymentUpdate() *GpuBenchmarkDeploymentUpdate {
	this := GpuBenchmarkDeploymentUpdate{}
	return &this
}

// NewGpuBenchmarkDeploymentUpdateWithDefaults instantiates a new GpuBenchmarkDeploymentUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDeploymentUpdateWithDefaults() *GpuBenchmarkDeploymentUpdate {
	this := GpuBenchmarkDeploymentUpdate{}
	return &this
}

// GetDatacenter returns the Datacenter field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentUpdate) GetDatacenter() string {
	if o == nil || o.Datacenter == nil {
		var ret string
		return ret
	}
	return *o.Datacenter
}

// GetDatacenterOk returns a tuple with the Datacenter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentUpdate) GetDatacenterOk() (*string, bool) {
	if o == nil || o.Datacenter == nil {
		return nil, false
	}
	return o.Datacenter, true
}

// HasDatacenter returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentUpdate) HasDatacenter() bool {
	return o != nil && o.Datacenter != nil
}

// SetDatacenter gets a reference to the given string and assigns it to the Datacenter field.
func (o *GpuBenchmarkDeploymentUpdate) SetDatacenter(v string) {
	o.Datacenter = &v
}

// GetEnv returns the Env field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentUpdate) GetEnv() string {
	if o == nil || o.Env == nil {
		var ret string
		return ret
	}
	return *o.Env
}

// GetEnvOk returns a tuple with the Env field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentUpdate) GetEnvOk() (*string, bool) {
	if o == nil || o.Env == nil {
		return nil, false
	}
	return o.Env, true
}

// HasEnv returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentUpdate) HasEnv() bool {
	return o != nil && o.Env != nil
}

// SetEnv gets a reference to the given string and assigns it to the Env field.
func (o *GpuBenchmarkDeploymentUpdate) SetEnv(v string) {
	o.Env = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentUpdate) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentUpdate) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentUpdate) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *GpuBenchmarkDeploymentUpdate) SetName(v string) {
	o.Name = &v
}

// GetNamespace returns the Namespace field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentUpdate) GetNamespace() string {
	if o == nil || o.Namespace == nil {
		var ret string
		return ret
	}
	return *o.Namespace
}

// GetNamespaceOk returns a tuple with the Namespace field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentUpdate) GetNamespaceOk() (*string, bool) {
	if o == nil || o.Namespace == nil {
		return nil, false
	}
	return o.Namespace, true
}

// HasNamespace returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentUpdate) HasNamespace() bool {
	return o != nil && o.Namespace != nil
}

// SetNamespace gets a reference to the given string and assigns it to the Namespace field.
func (o *GpuBenchmarkDeploymentUpdate) SetNamespace(v string) {
	o.Namespace = &v
}

// GetSource returns the Source field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentUpdate) GetSource() GpuBenchmarkDeploymentSource {
	if o == nil || o.Source == nil {
		var ret GpuBenchmarkDeploymentSource
		return ret
	}
	return *o.Source
}

// GetSourceOk returns a tuple with the Source field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentUpdate) GetSourceOk() (*GpuBenchmarkDeploymentSource, bool) {
	if o == nil || o.Source == nil {
		return nil, false
	}
	return o.Source, true
}

// HasSource returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentUpdate) HasSource() bool {
	return o != nil && o.Source != nil
}

// SetSource gets a reference to the given GpuBenchmarkDeploymentSource and assigns it to the Source field.
func (o *GpuBenchmarkDeploymentUpdate) SetSource(v GpuBenchmarkDeploymentSource) {
	o.Source = &v
}

// GetTagKey returns the TagKey field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentUpdate) GetTagKey() GpuBenchmarkDeploymentTagKey {
	if o == nil || o.TagKey == nil {
		var ret GpuBenchmarkDeploymentTagKey
		return ret
	}
	return *o.TagKey
}

// GetTagKeyOk returns a tuple with the TagKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentUpdate) GetTagKeyOk() (*GpuBenchmarkDeploymentTagKey, bool) {
	if o == nil || o.TagKey == nil {
		return nil, false
	}
	return o.TagKey, true
}

// HasTagKey returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentUpdate) HasTagKey() bool {
	return o != nil && o.TagKey != nil
}

// SetTagKey gets a reference to the given GpuBenchmarkDeploymentTagKey and assigns it to the TagKey field.
func (o *GpuBenchmarkDeploymentUpdate) SetTagKey(v GpuBenchmarkDeploymentTagKey) {
	o.TagKey = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDeploymentUpdate) MarshalJSON() ([]byte, error) {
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
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Namespace != nil {
		toSerialize["namespace"] = o.Namespace
	}
	if o.Source != nil {
		toSerialize["source"] = o.Source
	}
	if o.TagKey != nil {
		toSerialize["tag_key"] = o.TagKey
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDeploymentUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Datacenter *string                       `json:"datacenter,omitempty"`
		Env        *string                       `json:"env,omitempty"`
		Name       *string                       `json:"name,omitempty"`
		Namespace  *string                       `json:"namespace,omitempty"`
		Source     *GpuBenchmarkDeploymentSource `json:"source,omitempty"`
		TagKey     *GpuBenchmarkDeploymentTagKey `json:"tag_key,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	o.Name = all.Name
	o.Namespace = all.Namespace
	if all.Source != nil && !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = all.Source
	}
	if all.TagKey != nil && !all.TagKey.IsValid() {
		hasInvalidField = true
	} else {
		o.TagKey = all.TagKey
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
