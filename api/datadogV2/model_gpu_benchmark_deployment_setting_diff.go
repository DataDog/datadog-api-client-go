// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkDeploymentSettingDiff A setting of the deployment's start capture (`deployment_config.start`) that differs between the two runs.
type GpuBenchmarkDeploymentSettingDiff struct {
	// `engine`, `engine_version`, `model`, a group field such as `tensor_parallel`, or `settings.<name>` for an engine setting.
	Field string `json:"field"`
	// The value of the run compared with, empty when it was not reported.
	From string `json:"from"`
	// Where the engine setting of the run compared with was read: `manifest`, `metrics`, `endpoint`, `declared` or `baseten_api`.
	FromSource *string `json:"from_source,omitempty"`
	// The group's role, matched between the runs. Omitted for the capture's own fields.
	Role *string `json:"role,omitempty"`
	// The value of the run, empty when it was not reported.
	To string `json:"to"`
	// Where the engine setting of the run was read.
	ToSource *string `json:"to_source,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkDeploymentSettingDiff instantiates a new GpuBenchmarkDeploymentSettingDiff object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkDeploymentSettingDiff(field string, from string, to string) *GpuBenchmarkDeploymentSettingDiff {
	this := GpuBenchmarkDeploymentSettingDiff{}
	this.Field = field
	this.From = from
	this.To = to
	return &this
}

// NewGpuBenchmarkDeploymentSettingDiffWithDefaults instantiates a new GpuBenchmarkDeploymentSettingDiff object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkDeploymentSettingDiffWithDefaults() *GpuBenchmarkDeploymentSettingDiff {
	this := GpuBenchmarkDeploymentSettingDiff{}
	return &this
}

// GetField returns the Field field value.
func (o *GpuBenchmarkDeploymentSettingDiff) GetField() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) GetFieldOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *GpuBenchmarkDeploymentSettingDiff) SetField(v string) {
	o.Field = v
}

// GetFrom returns the From field value.
func (o *GpuBenchmarkDeploymentSettingDiff) GetFrom() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.From
}

// GetFromOk returns a tuple with the From field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) GetFromOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.From, true
}

// SetFrom sets field value.
func (o *GpuBenchmarkDeploymentSettingDiff) SetFrom(v string) {
	o.From = v
}

// GetFromSource returns the FromSource field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentSettingDiff) GetFromSource() string {
	if o == nil || o.FromSource == nil {
		var ret string
		return ret
	}
	return *o.FromSource
}

// GetFromSourceOk returns a tuple with the FromSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) GetFromSourceOk() (*string, bool) {
	if o == nil || o.FromSource == nil {
		return nil, false
	}
	return o.FromSource, true
}

// HasFromSource returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) HasFromSource() bool {
	return o != nil && o.FromSource != nil
}

// SetFromSource gets a reference to the given string and assigns it to the FromSource field.
func (o *GpuBenchmarkDeploymentSettingDiff) SetFromSource(v string) {
	o.FromSource = &v
}

// GetRole returns the Role field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentSettingDiff) GetRole() string {
	if o == nil || o.Role == nil {
		var ret string
		return ret
	}
	return *o.Role
}

// GetRoleOk returns a tuple with the Role field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) GetRoleOk() (*string, bool) {
	if o == nil || o.Role == nil {
		return nil, false
	}
	return o.Role, true
}

// HasRole returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) HasRole() bool {
	return o != nil && o.Role != nil
}

// SetRole gets a reference to the given string and assigns it to the Role field.
func (o *GpuBenchmarkDeploymentSettingDiff) SetRole(v string) {
	o.Role = &v
}

// GetTo returns the To field value.
func (o *GpuBenchmarkDeploymentSettingDiff) GetTo() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.To
}

// GetToOk returns a tuple with the To field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) GetToOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.To, true
}

// SetTo sets field value.
func (o *GpuBenchmarkDeploymentSettingDiff) SetTo(v string) {
	o.To = v
}

// GetToSource returns the ToSource field value if set, zero value otherwise.
func (o *GpuBenchmarkDeploymentSettingDiff) GetToSource() string {
	if o == nil || o.ToSource == nil {
		var ret string
		return ret
	}
	return *o.ToSource
}

// GetToSourceOk returns a tuple with the ToSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) GetToSourceOk() (*string, bool) {
	if o == nil || o.ToSource == nil {
		return nil, false
	}
	return o.ToSource, true
}

// HasToSource returns a boolean if a field has been set.
func (o *GpuBenchmarkDeploymentSettingDiff) HasToSource() bool {
	return o != nil && o.ToSource != nil
}

// SetToSource gets a reference to the given string and assigns it to the ToSource field.
func (o *GpuBenchmarkDeploymentSettingDiff) SetToSource(v string) {
	o.ToSource = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkDeploymentSettingDiff) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	toSerialize["from"] = o.From
	if o.FromSource != nil {
		toSerialize["from_source"] = o.FromSource
	}
	if o.Role != nil {
		toSerialize["role"] = o.Role
	}
	toSerialize["to"] = o.To
	if o.ToSource != nil {
		toSerialize["to_source"] = o.ToSource
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkDeploymentSettingDiff) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field      *string `json:"field"`
		From       *string `json:"from"`
		FromSource *string `json:"from_source,omitempty"`
		Role       *string `json:"role,omitempty"`
		To         *string `json:"to"`
		ToSource   *string `json:"to_source,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.From == nil {
		return fmt.Errorf("required field from missing")
	}
	if all.To == nil {
		return fmt.Errorf("required field to missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"field", "from", "from_source", "role", "to", "to_source"})
	} else {
		return err
	}
	o.Field = *all.Field
	o.From = *all.From
	o.FromSource = all.FromSource
	o.Role = all.Role
	o.To = *all.To
	o.ToSource = all.ToSource

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
