// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// APIKeyCreateAttributes Attributes used to create an API Key.
type APIKeyCreateAttributes struct {
	// The APIKeyCreateAttributes category.
	Category *string `json:"category,omitempty"`
	// Name of the API key.
	Name string `json:"name"`
	// Whether the API key can enroll a Private Action Runner.
	PrivateActionRunnerEnrollEnabled *bool `json:"private_action_runner_enroll_enabled,omitempty"`
	// The APIKeyCreateAttributes remote_config_read_enabled.
	RemoteConfigReadEnabled *bool `json:"remote_config_read_enabled,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAPIKeyCreateAttributes instantiates a new APIKeyCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAPIKeyCreateAttributes(name string) *APIKeyCreateAttributes {
	this := APIKeyCreateAttributes{}
	this.Name = name
	return &this
}

// NewAPIKeyCreateAttributesWithDefaults instantiates a new APIKeyCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAPIKeyCreateAttributesWithDefaults() *APIKeyCreateAttributes {
	this := APIKeyCreateAttributes{}
	return &this
}

// GetCategory returns the Category field value if set, zero value otherwise.
func (o *APIKeyCreateAttributes) GetCategory() string {
	if o == nil || o.Category == nil {
		var ret string
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *APIKeyCreateAttributes) GetCategoryOk() (*string, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *APIKeyCreateAttributes) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given string and assigns it to the Category field.
func (o *APIKeyCreateAttributes) SetCategory(v string) {
	o.Category = &v
}

// GetName returns the Name field value.
func (o *APIKeyCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *APIKeyCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *APIKeyCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetPrivateActionRunnerEnrollEnabled returns the PrivateActionRunnerEnrollEnabled field value if set, zero value otherwise.
func (o *APIKeyCreateAttributes) GetPrivateActionRunnerEnrollEnabled() bool {
	if o == nil || o.PrivateActionRunnerEnrollEnabled == nil {
		var ret bool
		return ret
	}
	return *o.PrivateActionRunnerEnrollEnabled
}

// GetPrivateActionRunnerEnrollEnabledOk returns a tuple with the PrivateActionRunnerEnrollEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *APIKeyCreateAttributes) GetPrivateActionRunnerEnrollEnabledOk() (*bool, bool) {
	if o == nil || o.PrivateActionRunnerEnrollEnabled == nil {
		return nil, false
	}
	return o.PrivateActionRunnerEnrollEnabled, true
}

// HasPrivateActionRunnerEnrollEnabled returns a boolean if a field has been set.
func (o *APIKeyCreateAttributes) HasPrivateActionRunnerEnrollEnabled() bool {
	return o != nil && o.PrivateActionRunnerEnrollEnabled != nil
}

// SetPrivateActionRunnerEnrollEnabled gets a reference to the given bool and assigns it to the PrivateActionRunnerEnrollEnabled field.
func (o *APIKeyCreateAttributes) SetPrivateActionRunnerEnrollEnabled(v bool) {
	o.PrivateActionRunnerEnrollEnabled = &v
}

// GetRemoteConfigReadEnabled returns the RemoteConfigReadEnabled field value if set, zero value otherwise.
func (o *APIKeyCreateAttributes) GetRemoteConfigReadEnabled() bool {
	if o == nil || o.RemoteConfigReadEnabled == nil {
		var ret bool
		return ret
	}
	return *o.RemoteConfigReadEnabled
}

// GetRemoteConfigReadEnabledOk returns a tuple with the RemoteConfigReadEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *APIKeyCreateAttributes) GetRemoteConfigReadEnabledOk() (*bool, bool) {
	if o == nil || o.RemoteConfigReadEnabled == nil {
		return nil, false
	}
	return o.RemoteConfigReadEnabled, true
}

// HasRemoteConfigReadEnabled returns a boolean if a field has been set.
func (o *APIKeyCreateAttributes) HasRemoteConfigReadEnabled() bool {
	return o != nil && o.RemoteConfigReadEnabled != nil
}

// SetRemoteConfigReadEnabled gets a reference to the given bool and assigns it to the RemoteConfigReadEnabled field.
func (o *APIKeyCreateAttributes) SetRemoteConfigReadEnabled(v bool) {
	o.RemoteConfigReadEnabled = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o APIKeyCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Category != nil {
		toSerialize["category"] = o.Category
	}
	toSerialize["name"] = o.Name
	if o.PrivateActionRunnerEnrollEnabled != nil {
		toSerialize["private_action_runner_enroll_enabled"] = o.PrivateActionRunnerEnrollEnabled
	}
	if o.RemoteConfigReadEnabled != nil {
		toSerialize["remote_config_read_enabled"] = o.RemoteConfigReadEnabled
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *APIKeyCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category                         *string `json:"category,omitempty"`
		Name                             *string `json:"name"`
		PrivateActionRunnerEnrollEnabled *bool   `json:"private_action_runner_enroll_enabled,omitempty"`
		RemoteConfigReadEnabled          *bool   `json:"remote_config_read_enabled,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "name", "private_action_runner_enroll_enabled", "remote_config_read_enabled"})
	} else {
		return err
	}
	o.Category = all.Category
	o.Name = *all.Name
	o.PrivateActionRunnerEnrollEnabled = all.PrivateActionRunnerEnrollEnabled
	o.RemoteConfigReadEnabled = all.RemoteConfigReadEnabled

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
