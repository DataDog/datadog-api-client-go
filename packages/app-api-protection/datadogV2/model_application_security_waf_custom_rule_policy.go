// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafCustomRulePolicy The settings of the WAF custom rule in a WAF policy.
type ApplicationSecurityWafCustomRulePolicy struct {
	// Indicates whether the WAF custom rule blocks requests in this policy.
	Blocking *bool `json:"blocking,omitempty"`
	// Indicates whether the WAF custom rule is enabled in this policy.
	Enabled *bool `json:"enabled,omitempty"`
	// The identifier of an existing WAF policy. Creating a WAF custom rule with an unknown identifier returns a `404` error. Updating an existing WAF custom rule does not check the identifier.
	PolicyId string `json:"policy_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafCustomRulePolicy instantiates a new ApplicationSecurityWafCustomRulePolicy object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafCustomRulePolicy(policyId string) *ApplicationSecurityWafCustomRulePolicy {
	this := ApplicationSecurityWafCustomRulePolicy{}
	this.PolicyId = policyId
	return &this
}

// NewApplicationSecurityWafCustomRulePolicyWithDefaults instantiates a new ApplicationSecurityWafCustomRulePolicy object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafCustomRulePolicyWithDefaults() *ApplicationSecurityWafCustomRulePolicy {
	this := ApplicationSecurityWafCustomRulePolicy{}
	return &this
}

// GetBlocking returns the Blocking field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRulePolicy) GetBlocking() bool {
	if o == nil || o.Blocking == nil {
		var ret bool
		return ret
	}
	return *o.Blocking
}

// GetBlockingOk returns a tuple with the Blocking field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRulePolicy) GetBlockingOk() (*bool, bool) {
	if o == nil || o.Blocking == nil {
		return nil, false
	}
	return o.Blocking, true
}

// HasBlocking returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRulePolicy) HasBlocking() bool {
	return o != nil && o.Blocking != nil
}

// SetBlocking gets a reference to the given bool and assigns it to the Blocking field.
func (o *ApplicationSecurityWafCustomRulePolicy) SetBlocking(v bool) {
	o.Blocking = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRulePolicy) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRulePolicy) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRulePolicy) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *ApplicationSecurityWafCustomRulePolicy) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetPolicyId returns the PolicyId field value.
func (o *ApplicationSecurityWafCustomRulePolicy) GetPolicyId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.PolicyId
}

// GetPolicyIdOk returns a tuple with the PolicyId field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRulePolicy) GetPolicyIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PolicyId, true
}

// SetPolicyId sets field value.
func (o *ApplicationSecurityWafCustomRulePolicy) SetPolicyId(v string) {
	o.PolicyId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafCustomRulePolicy) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Blocking != nil {
		toSerialize["blocking"] = o.Blocking
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	toSerialize["policy_id"] = o.PolicyId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafCustomRulePolicy) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Blocking *bool   `json:"blocking,omitempty"`
		Enabled  *bool   `json:"enabled,omitempty"`
		PolicyId *string `json:"policy_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.PolicyId == nil {
		return fmt.Errorf("required field policy_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"blocking", "enabled", "policy_id"})
	} else {
		return err
	}
	o.Blocking = all.Blocking
	o.Enabled = all.Enabled
	o.PolicyId = *all.PolicyId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
