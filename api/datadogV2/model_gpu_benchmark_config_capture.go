// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConfigCapture The deployment's configuration at one phase of the run.
type GpuBenchmarkConfigCapture struct {
	// When the configuration was read.
	CapturedAt time.Time `json:"captured_at"`
	// Inference engine of the deployment.
	Engine GpuBenchmarkInferenceEngine `json:"engine"`
	// Version of the engine.
	EngineVersion *string `json:"engine_version,omitempty"`
	// Groups of workers, by role.
	Groups []GpuBenchmarkConfigGroup `json:"groups"`
	// Model served.
	Model *string `json:"model,omitempty"`
	// Whether every source of the configuration was read: `complete`, `partial` (a source could not be read) or `failed` (none could).
	Status GpuBenchmarkConfigCaptureStatus `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkConfigCapture instantiates a new GpuBenchmarkConfigCapture object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkConfigCapture(capturedAt time.Time, engine GpuBenchmarkInferenceEngine, groups []GpuBenchmarkConfigGroup, status GpuBenchmarkConfigCaptureStatus) *GpuBenchmarkConfigCapture {
	this := GpuBenchmarkConfigCapture{}
	this.CapturedAt = capturedAt
	this.Engine = engine
	this.Groups = groups
	this.Status = status
	return &this
}

// NewGpuBenchmarkConfigCaptureWithDefaults instantiates a new GpuBenchmarkConfigCapture object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkConfigCaptureWithDefaults() *GpuBenchmarkConfigCapture {
	this := GpuBenchmarkConfigCapture{}
	return &this
}

// GetCapturedAt returns the CapturedAt field value.
func (o *GpuBenchmarkConfigCapture) GetCapturedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CapturedAt
}

// GetCapturedAtOk returns a tuple with the CapturedAt field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigCapture) GetCapturedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CapturedAt, true
}

// SetCapturedAt sets field value.
func (o *GpuBenchmarkConfigCapture) SetCapturedAt(v time.Time) {
	o.CapturedAt = v
}

// GetEngine returns the Engine field value.
func (o *GpuBenchmarkConfigCapture) GetEngine() GpuBenchmarkInferenceEngine {
	if o == nil {
		var ret GpuBenchmarkInferenceEngine
		return ret
	}
	return o.Engine
}

// GetEngineOk returns a tuple with the Engine field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigCapture) GetEngineOk() (*GpuBenchmarkInferenceEngine, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Engine, true
}

// SetEngine sets field value.
func (o *GpuBenchmarkConfigCapture) SetEngine(v GpuBenchmarkInferenceEngine) {
	o.Engine = v
}

// GetEngineVersion returns the EngineVersion field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigCapture) GetEngineVersion() string {
	if o == nil || o.EngineVersion == nil {
		var ret string
		return ret
	}
	return *o.EngineVersion
}

// GetEngineVersionOk returns a tuple with the EngineVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigCapture) GetEngineVersionOk() (*string, bool) {
	if o == nil || o.EngineVersion == nil {
		return nil, false
	}
	return o.EngineVersion, true
}

// HasEngineVersion returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigCapture) HasEngineVersion() bool {
	return o != nil && o.EngineVersion != nil
}

// SetEngineVersion gets a reference to the given string and assigns it to the EngineVersion field.
func (o *GpuBenchmarkConfigCapture) SetEngineVersion(v string) {
	o.EngineVersion = &v
}

// GetGroups returns the Groups field value.
func (o *GpuBenchmarkConfigCapture) GetGroups() []GpuBenchmarkConfigGroup {
	if o == nil {
		var ret []GpuBenchmarkConfigGroup
		return ret
	}
	return o.Groups
}

// GetGroupsOk returns a tuple with the Groups field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigCapture) GetGroupsOk() (*[]GpuBenchmarkConfigGroup, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Groups, true
}

// SetGroups sets field value.
func (o *GpuBenchmarkConfigCapture) SetGroups(v []GpuBenchmarkConfigGroup) {
	o.Groups = v
}

// GetModel returns the Model field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigCapture) GetModel() string {
	if o == nil || o.Model == nil {
		var ret string
		return ret
	}
	return *o.Model
}

// GetModelOk returns a tuple with the Model field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigCapture) GetModelOk() (*string, bool) {
	if o == nil || o.Model == nil {
		return nil, false
	}
	return o.Model, true
}

// HasModel returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigCapture) HasModel() bool {
	return o != nil && o.Model != nil
}

// SetModel gets a reference to the given string and assigns it to the Model field.
func (o *GpuBenchmarkConfigCapture) SetModel(v string) {
	o.Model = &v
}

// GetStatus returns the Status field value.
func (o *GpuBenchmarkConfigCapture) GetStatus() GpuBenchmarkConfigCaptureStatus {
	if o == nil {
		var ret GpuBenchmarkConfigCaptureStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigCapture) GetStatusOk() (*GpuBenchmarkConfigCaptureStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *GpuBenchmarkConfigCapture) SetStatus(v GpuBenchmarkConfigCaptureStatus) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkConfigCapture) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CapturedAt.Nanosecond() == 0 {
		toSerialize["captured_at"] = o.CapturedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["captured_at"] = o.CapturedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["engine"] = o.Engine
	if o.EngineVersion != nil {
		toSerialize["engine_version"] = o.EngineVersion
	}
	toSerialize["groups"] = o.Groups
	if o.Model != nil {
		toSerialize["model"] = o.Model
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkConfigCapture) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CapturedAt    *time.Time                       `json:"captured_at"`
		Engine        *GpuBenchmarkInferenceEngine     `json:"engine"`
		EngineVersion *string                          `json:"engine_version,omitempty"`
		Groups        *[]GpuBenchmarkConfigGroup       `json:"groups"`
		Model         *string                          `json:"model,omitempty"`
		Status        *GpuBenchmarkConfigCaptureStatus `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CapturedAt == nil {
		return fmt.Errorf("required field captured_at missing")
	}
	if all.Engine == nil {
		return fmt.Errorf("required field engine missing")
	}
	if all.Groups == nil {
		return fmt.Errorf("required field groups missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"captured_at", "engine", "engine_version", "groups", "model", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CapturedAt = *all.CapturedAt
	if !all.Engine.IsValid() {
		hasInvalidField = true
	} else {
		o.Engine = *all.Engine
	}
	o.EngineVersion = all.EngineVersion
	o.Groups = *all.Groups
	o.Model = all.Model
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
