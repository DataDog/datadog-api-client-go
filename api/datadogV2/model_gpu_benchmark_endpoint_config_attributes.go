// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkEndpointConfigAttributes How a hosted endpoint was configured during the run.
type GpuBenchmarkEndpointConfigAttributes struct {
	// When the configuration was read. Defaults to when it is declared.
	CapturedAt *time.Time `json:"captured_at,omitempty"`
	// Inference engine of the deployment.
	Engine *GpuBenchmarkInferenceEngine `json:"engine,omitempty"`
	// Version of the engine.
	EngineVersion *string `json:"engine_version,omitempty"`
	// Groups of workers, by role, each role at most once.
	Groups []GpuBenchmarkEndpointConfigGroup `json:"groups"`
	// Model served.
	Model *string `json:"model,omitempty"`
	// Where the declared configuration came from: written by hand (`declared`), or read from the Baseten API (`baseten_api`).
	Source GpuBenchmarkEndpointConfigSource `json:"source"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkEndpointConfigAttributes instantiates a new GpuBenchmarkEndpointConfigAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkEndpointConfigAttributes(groups []GpuBenchmarkEndpointConfigGroup, source GpuBenchmarkEndpointConfigSource) *GpuBenchmarkEndpointConfigAttributes {
	this := GpuBenchmarkEndpointConfigAttributes{}
	this.Groups = groups
	this.Source = source
	return &this
}

// NewGpuBenchmarkEndpointConfigAttributesWithDefaults instantiates a new GpuBenchmarkEndpointConfigAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkEndpointConfigAttributesWithDefaults() *GpuBenchmarkEndpointConfigAttributes {
	this := GpuBenchmarkEndpointConfigAttributes{}
	return &this
}

// GetCapturedAt returns the CapturedAt field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointConfigAttributes) GetCapturedAt() time.Time {
	if o == nil || o.CapturedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CapturedAt
}

// GetCapturedAtOk returns a tuple with the CapturedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) GetCapturedAtOk() (*time.Time, bool) {
	if o == nil || o.CapturedAt == nil {
		return nil, false
	}
	return o.CapturedAt, true
}

// HasCapturedAt returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) HasCapturedAt() bool {
	return o != nil && o.CapturedAt != nil
}

// SetCapturedAt gets a reference to the given time.Time and assigns it to the CapturedAt field.
func (o *GpuBenchmarkEndpointConfigAttributes) SetCapturedAt(v time.Time) {
	o.CapturedAt = &v
}

// GetEngine returns the Engine field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointConfigAttributes) GetEngine() GpuBenchmarkInferenceEngine {
	if o == nil || o.Engine == nil {
		var ret GpuBenchmarkInferenceEngine
		return ret
	}
	return *o.Engine
}

// GetEngineOk returns a tuple with the Engine field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) GetEngineOk() (*GpuBenchmarkInferenceEngine, bool) {
	if o == nil || o.Engine == nil {
		return nil, false
	}
	return o.Engine, true
}

// HasEngine returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) HasEngine() bool {
	return o != nil && o.Engine != nil
}

// SetEngine gets a reference to the given GpuBenchmarkInferenceEngine and assigns it to the Engine field.
func (o *GpuBenchmarkEndpointConfigAttributes) SetEngine(v GpuBenchmarkInferenceEngine) {
	o.Engine = &v
}

// GetEngineVersion returns the EngineVersion field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointConfigAttributes) GetEngineVersion() string {
	if o == nil || o.EngineVersion == nil {
		var ret string
		return ret
	}
	return *o.EngineVersion
}

// GetEngineVersionOk returns a tuple with the EngineVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) GetEngineVersionOk() (*string, bool) {
	if o == nil || o.EngineVersion == nil {
		return nil, false
	}
	return o.EngineVersion, true
}

// HasEngineVersion returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) HasEngineVersion() bool {
	return o != nil && o.EngineVersion != nil
}

// SetEngineVersion gets a reference to the given string and assigns it to the EngineVersion field.
func (o *GpuBenchmarkEndpointConfigAttributes) SetEngineVersion(v string) {
	o.EngineVersion = &v
}

// GetGroups returns the Groups field value.
func (o *GpuBenchmarkEndpointConfigAttributes) GetGroups() []GpuBenchmarkEndpointConfigGroup {
	if o == nil {
		var ret []GpuBenchmarkEndpointConfigGroup
		return ret
	}
	return o.Groups
}

// GetGroupsOk returns a tuple with the Groups field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) GetGroupsOk() (*[]GpuBenchmarkEndpointConfigGroup, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Groups, true
}

// SetGroups sets field value.
func (o *GpuBenchmarkEndpointConfigAttributes) SetGroups(v []GpuBenchmarkEndpointConfigGroup) {
	o.Groups = v
}

// GetModel returns the Model field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointConfigAttributes) GetModel() string {
	if o == nil || o.Model == nil {
		var ret string
		return ret
	}
	return *o.Model
}

// GetModelOk returns a tuple with the Model field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) GetModelOk() (*string, bool) {
	if o == nil || o.Model == nil {
		return nil, false
	}
	return o.Model, true
}

// HasModel returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) HasModel() bool {
	return o != nil && o.Model != nil
}

// SetModel gets a reference to the given string and assigns it to the Model field.
func (o *GpuBenchmarkEndpointConfigAttributes) SetModel(v string) {
	o.Model = &v
}

// GetSource returns the Source field value.
func (o *GpuBenchmarkEndpointConfigAttributes) GetSource() GpuBenchmarkEndpointConfigSource {
	if o == nil {
		var ret GpuBenchmarkEndpointConfigSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointConfigAttributes) GetSourceOk() (*GpuBenchmarkEndpointConfigSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *GpuBenchmarkEndpointConfigAttributes) SetSource(v GpuBenchmarkEndpointConfigSource) {
	o.Source = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkEndpointConfigAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CapturedAt != nil {
		if o.CapturedAt.Nanosecond() == 0 {
			toSerialize["captured_at"] = o.CapturedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["captured_at"] = o.CapturedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Engine != nil {
		toSerialize["engine"] = o.Engine
	}
	if o.EngineVersion != nil {
		toSerialize["engine_version"] = o.EngineVersion
	}
	toSerialize["groups"] = o.Groups
	if o.Model != nil {
		toSerialize["model"] = o.Model
	}
	toSerialize["source"] = o.Source

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkEndpointConfigAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CapturedAt    *time.Time                         `json:"captured_at,omitempty"`
		Engine        *GpuBenchmarkInferenceEngine       `json:"engine,omitempty"`
		EngineVersion *string                            `json:"engine_version,omitempty"`
		Groups        *[]GpuBenchmarkEndpointConfigGroup `json:"groups"`
		Model         *string                            `json:"model,omitempty"`
		Source        *GpuBenchmarkEndpointConfigSource  `json:"source"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Groups == nil {
		return fmt.Errorf("required field groups missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"captured_at", "engine", "engine_version", "groups", "model", "source"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CapturedAt = all.CapturedAt
	if all.Engine != nil && !all.Engine.IsValid() {
		hasInvalidField = true
	} else {
		o.Engine = all.Engine
	}
	o.EngineVersion = all.EngineVersion
	o.Groups = *all.Groups
	o.Model = all.Model
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
