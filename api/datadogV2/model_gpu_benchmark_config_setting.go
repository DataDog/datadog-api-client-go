// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConfigSetting One of the engine's other settings: an argument, an engine environment variable (named `env.<NAME>`), or a value the engine reported.
type GpuBenchmarkConfigSetting struct {
	// Name of the setting.
	Name string `json:"name"`
	// Where a setting was read: the deployment's manifest, its metrics, or its endpoint; or, for a configuration the client declared, `declared` or `baseten_api` (read from the Baseten API).
	Source GpuBenchmarkConfigSettingSource `json:"source"`
	// Value of the setting.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkConfigSetting instantiates a new GpuBenchmarkConfigSetting object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkConfigSetting(name string, source GpuBenchmarkConfigSettingSource, value string) *GpuBenchmarkConfigSetting {
	this := GpuBenchmarkConfigSetting{}
	this.Name = name
	this.Source = source
	this.Value = value
	return &this
}

// NewGpuBenchmarkConfigSettingWithDefaults instantiates a new GpuBenchmarkConfigSetting object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkConfigSettingWithDefaults() *GpuBenchmarkConfigSetting {
	this := GpuBenchmarkConfigSetting{}
	return &this
}

// GetName returns the Name field value.
func (o *GpuBenchmarkConfigSetting) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigSetting) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *GpuBenchmarkConfigSetting) SetName(v string) {
	o.Name = v
}

// GetSource returns the Source field value.
func (o *GpuBenchmarkConfigSetting) GetSource() GpuBenchmarkConfigSettingSource {
	if o == nil {
		var ret GpuBenchmarkConfigSettingSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigSetting) GetSourceOk() (*GpuBenchmarkConfigSettingSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *GpuBenchmarkConfigSetting) SetSource(v GpuBenchmarkConfigSettingSource) {
	o.Source = v
}

// GetValue returns the Value field value.
func (o *GpuBenchmarkConfigSetting) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigSetting) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *GpuBenchmarkConfigSetting) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkConfigSetting) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	toSerialize["source"] = o.Source
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkConfigSetting) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name   *string                          `json:"name"`
		Source *GpuBenchmarkConfigSettingSource `json:"source"`
		Value  *string                          `json:"value"`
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
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"name", "source", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Name = *all.Name
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
