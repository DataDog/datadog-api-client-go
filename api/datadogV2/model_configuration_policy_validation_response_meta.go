// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyValidationResponseMeta Suggested configuration policies the change would break. These warn but don't block.
type ConfigurationPolicyValidationResponseMeta struct {
	// Configuration policies with `enforced: false` that the change would break.
	UnenforcedPolicies []ConfigurationPolicyData `json:"unenforced_policies"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyValidationResponseMeta instantiates a new ConfigurationPolicyValidationResponseMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyValidationResponseMeta(unenforcedPolicies []ConfigurationPolicyData) *ConfigurationPolicyValidationResponseMeta {
	this := ConfigurationPolicyValidationResponseMeta{}
	this.UnenforcedPolicies = unenforcedPolicies
	return &this
}

// NewConfigurationPolicyValidationResponseMetaWithDefaults instantiates a new ConfigurationPolicyValidationResponseMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyValidationResponseMetaWithDefaults() *ConfigurationPolicyValidationResponseMeta {
	this := ConfigurationPolicyValidationResponseMeta{}
	return &this
}

// GetUnenforcedPolicies returns the UnenforcedPolicies field value.
func (o *ConfigurationPolicyValidationResponseMeta) GetUnenforcedPolicies() []ConfigurationPolicyData {
	if o == nil {
		var ret []ConfigurationPolicyData
		return ret
	}
	return o.UnenforcedPolicies
}

// GetUnenforcedPoliciesOk returns a tuple with the UnenforcedPolicies field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationResponseMeta) GetUnenforcedPoliciesOk() (*[]ConfigurationPolicyData, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UnenforcedPolicies, true
}

// SetUnenforcedPolicies sets field value.
func (o *ConfigurationPolicyValidationResponseMeta) SetUnenforcedPolicies(v []ConfigurationPolicyData) {
	o.UnenforcedPolicies = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyValidationResponseMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["unenforced_policies"] = o.UnenforcedPolicies

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyValidationResponseMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		UnenforcedPolicies *[]ConfigurationPolicyData `json:"unenforced_policies"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.UnenforcedPolicies == nil {
		return fmt.Errorf("required field unenforced_policies missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"unenforced_policies"})
	} else {
		return err
	}
	o.UnenforcedPolicies = *all.UnenforcedPolicies

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
