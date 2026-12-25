// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudWorkloadSecurityAgentPolicyCreateAttributes Create a new Cloud Workload Security Agent policy
type CloudWorkloadSecurityAgentPolicyCreateAttributes struct {
	// The ID of a custom policy to copy. The new policy starts with the rules of that policy and, unless
	// `hostTags` or `hostTagsLists` is set, its host tags.
	// Datadog-managed policies cannot be cloned.
	Clones *string `json:"clones,omitempty"`
	// The description of the policy
	Description *string `json:"description,omitempty"`
	// Whether the policy is enabled. Defaults to `true`. A policy created with `clones` is always created disabled.
	Enabled *bool `json:"enabled,omitempty"`
	// The host tags defining where this policy is deployed.
	// Deprecated: use `hostTagsLists` instead. `hostTags` and `hostTagsLists` cannot both be set.
	// Deprecated
	HostTags []string `json:"hostTags,omitempty"`
	// The host tags defining where this policy is deployed, the inner values are linked with AND, the outer values
	// are linked with OR.
	// `hostTags` and `hostTagsLists` cannot both be set.
	HostTagsLists [][]string `json:"hostTagsLists,omitempty"`
	// The name of the policy. It must be unique: a name already used by another policy returns a `400` error.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCloudWorkloadSecurityAgentPolicyCreateAttributes instantiates a new CloudWorkloadSecurityAgentPolicyCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCloudWorkloadSecurityAgentPolicyCreateAttributes(name string) *CloudWorkloadSecurityAgentPolicyCreateAttributes {
	this := CloudWorkloadSecurityAgentPolicyCreateAttributes{}
	this.Name = name
	return &this
}

// NewCloudWorkloadSecurityAgentPolicyCreateAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCloudWorkloadSecurityAgentPolicyCreateAttributesWithDefaults() *CloudWorkloadSecurityAgentPolicyCreateAttributes {
	this := CloudWorkloadSecurityAgentPolicyCreateAttributes{}
	return &this
}

// GetClones returns the Clones field value if set, zero value otherwise.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetClones() string {
	if o == nil || o.Clones == nil {
		var ret string
		return ret
	}
	return *o.Clones
}

// GetClonesOk returns a tuple with the Clones field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetClonesOk() (*string, bool) {
	if o == nil || o.Clones == nil {
		return nil, false
	}
	return o.Clones, true
}

// HasClones returns a boolean if a field has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasClones() bool {
	return o != nil && o.Clones != nil
}

// SetClones gets a reference to the given string and assigns it to the Clones field.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetClones(v string) {
	o.Clones = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetHostTags returns the HostTags field value if set, zero value otherwise.
// Deprecated
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTags() []string {
	if o == nil || o.HostTags == nil {
		var ret []string
		return ret
	}
	return o.HostTags
}

// GetHostTagsOk returns a tuple with the HostTags field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTagsOk() (*[]string, bool) {
	if o == nil || o.HostTags == nil {
		return nil, false
	}
	return &o.HostTags, true
}

// HasHostTags returns a boolean if a field has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasHostTags() bool {
	return o != nil && o.HostTags != nil
}

// SetHostTags gets a reference to the given []string and assigns it to the HostTags field.
// Deprecated
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetHostTags(v []string) {
	o.HostTags = v
}

// GetHostTagsLists returns the HostTagsLists field value if set, zero value otherwise.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTagsLists() [][]string {
	if o == nil || o.HostTagsLists == nil {
		var ret [][]string
		return ret
	}
	return o.HostTagsLists
}

// GetHostTagsListsOk returns a tuple with the HostTagsLists field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTagsListsOk() (*[][]string, bool) {
	if o == nil || o.HostTagsLists == nil {
		return nil, false
	}
	return &o.HostTagsLists, true
}

// HasHostTagsLists returns a boolean if a field has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasHostTagsLists() bool {
	return o != nil && o.HostTagsLists != nil
}

// SetHostTagsLists gets a reference to the given [][]string and assigns it to the HostTagsLists field.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetHostTagsLists(v [][]string) {
	o.HostTagsLists = v
}

// GetName returns the Name field value.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CloudWorkloadSecurityAgentPolicyCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Clones != nil {
		toSerialize["clones"] = o.Clones
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.HostTags != nil {
		toSerialize["hostTags"] = o.HostTags
	}
	if o.HostTagsLists != nil {
		toSerialize["hostTagsLists"] = o.HostTagsLists
	}
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Clones        *string    `json:"clones,omitempty"`
		Description   *string    `json:"description,omitempty"`
		Enabled       *bool      `json:"enabled,omitempty"`
		HostTags      []string   `json:"hostTags,omitempty"`
		HostTagsLists [][]string `json:"hostTagsLists,omitempty"`
		Name          *string    `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"clones", "description", "enabled", "hostTags", "hostTagsLists", "name"})
	} else {
		return err
	}
	o.Clones = all.Clones
	o.Description = all.Description
	o.Enabled = all.Enabled
	o.HostTags = all.HostTags
	o.HostTagsLists = all.HostTagsLists
	o.Name = *all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
