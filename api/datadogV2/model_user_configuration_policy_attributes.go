// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserConfigurationPolicyAttributes A configuration policy that applies to a user, with whether the user complies with it.
type UserConfigurationPolicyAttributes struct {
	// Whether the user's current notification rules satisfy the configuration policy.
	Compliant bool `json:"compliant"`
	// Whether the configuration policy is evaluated.
	Enabled bool `json:"enabled"`
	// Whether the configuration policy blocks notification rule changes that would break it.
	Enforced bool `json:"enforced"`
	// The kind of requirement the configuration policy enforces. `notification_profile` checks responders' notification rules.
	PolicyType ConfigurationPolicyPolicyType `json:"policy_type"`
	// The notification requirement. A responder satisfies it with at least one notification rule for `urgency` that uses `channel` and notifies within `max_delay_minutes`.
	Scope ConfigurationPolicyScope `json:"scope"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewUserConfigurationPolicyAttributes instantiates a new UserConfigurationPolicyAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUserConfigurationPolicyAttributes(compliant bool, enabled bool, enforced bool, policyType ConfigurationPolicyPolicyType, scope ConfigurationPolicyScope) *UserConfigurationPolicyAttributes {
	this := UserConfigurationPolicyAttributes{}
	this.Compliant = compliant
	this.Enabled = enabled
	this.Enforced = enforced
	this.PolicyType = policyType
	this.Scope = scope
	return &this
}

// NewUserConfigurationPolicyAttributesWithDefaults instantiates a new UserConfigurationPolicyAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUserConfigurationPolicyAttributesWithDefaults() *UserConfigurationPolicyAttributes {
	this := UserConfigurationPolicyAttributes{}
	var policyType ConfigurationPolicyPolicyType = CONFIGURATIONPOLICYPOLICYTYPE_NOTIFICATION_PROFILE
	this.PolicyType = policyType
	return &this
}

// GetCompliant returns the Compliant field value.
func (o *UserConfigurationPolicyAttributes) GetCompliant() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Compliant
}

// GetCompliantOk returns a tuple with the Compliant field value
// and a boolean to check if the value has been set.
func (o *UserConfigurationPolicyAttributes) GetCompliantOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Compliant, true
}

// SetCompliant sets field value.
func (o *UserConfigurationPolicyAttributes) SetCompliant(v bool) {
	o.Compliant = v
}

// GetEnabled returns the Enabled field value.
func (o *UserConfigurationPolicyAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *UserConfigurationPolicyAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *UserConfigurationPolicyAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetEnforced returns the Enforced field value.
func (o *UserConfigurationPolicyAttributes) GetEnforced() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enforced
}

// GetEnforcedOk returns a tuple with the Enforced field value
// and a boolean to check if the value has been set.
func (o *UserConfigurationPolicyAttributes) GetEnforcedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enforced, true
}

// SetEnforced sets field value.
func (o *UserConfigurationPolicyAttributes) SetEnforced(v bool) {
	o.Enforced = v
}

// GetPolicyType returns the PolicyType field value.
func (o *UserConfigurationPolicyAttributes) GetPolicyType() ConfigurationPolicyPolicyType {
	if o == nil {
		var ret ConfigurationPolicyPolicyType
		return ret
	}
	return o.PolicyType
}

// GetPolicyTypeOk returns a tuple with the PolicyType field value
// and a boolean to check if the value has been set.
func (o *UserConfigurationPolicyAttributes) GetPolicyTypeOk() (*ConfigurationPolicyPolicyType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PolicyType, true
}

// SetPolicyType sets field value.
func (o *UserConfigurationPolicyAttributes) SetPolicyType(v ConfigurationPolicyPolicyType) {
	o.PolicyType = v
}

// GetScope returns the Scope field value.
func (o *UserConfigurationPolicyAttributes) GetScope() ConfigurationPolicyScope {
	if o == nil {
		var ret ConfigurationPolicyScope
		return ret
	}
	return o.Scope
}

// GetScopeOk returns a tuple with the Scope field value
// and a boolean to check if the value has been set.
func (o *UserConfigurationPolicyAttributes) GetScopeOk() (*ConfigurationPolicyScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Scope, true
}

// SetScope sets field value.
func (o *UserConfigurationPolicyAttributes) SetScope(v ConfigurationPolicyScope) {
	o.Scope = v
}

// MarshalJSON serializes the struct using spec logic.
func (o UserConfigurationPolicyAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["compliant"] = o.Compliant
	toSerialize["enabled"] = o.Enabled
	toSerialize["enforced"] = o.Enforced
	toSerialize["policy_type"] = o.PolicyType
	toSerialize["scope"] = o.Scope

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UserConfigurationPolicyAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Compliant  *bool                          `json:"compliant"`
		Enabled    *bool                          `json:"enabled"`
		Enforced   *bool                          `json:"enforced"`
		PolicyType *ConfigurationPolicyPolicyType `json:"policy_type"`
		Scope      *ConfigurationPolicyScope      `json:"scope"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Compliant == nil {
		return fmt.Errorf("required field compliant missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.Enforced == nil {
		return fmt.Errorf("required field enforced missing")
	}
	if all.PolicyType == nil {
		return fmt.Errorf("required field policy_type missing")
	}
	if all.Scope == nil {
		return fmt.Errorf("required field scope missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"compliant", "enabled", "enforced", "policy_type", "scope"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Compliant = *all.Compliant
	o.Enabled = *all.Enabled
	o.Enforced = *all.Enforced
	if !all.PolicyType.IsValid() {
		hasInvalidField = true
	} else {
		o.PolicyType = *all.PolicyType
	}
	if all.Scope.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Scope = *all.Scope

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
