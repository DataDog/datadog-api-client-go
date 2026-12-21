// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyAttributes Attributes of a configuration policy.
type ConfigurationPolicyAttributes struct {
	// The share of responders the policy applies to who comply with it, from `0` to `1`, as of the last evaluation. Policies that have not been evaluated yet report `1`.
	ComplianceScore float64 `json:"compliance_score"`
	// Whether the configuration policy is evaluated.
	Enabled bool `json:"enabled"`
	// Whether the configuration policy blocks notification rule changes that would break it. When `false`, the policy only warns.
	Enforced bool `json:"enforced"`
	// When responders were last evaluated against the configuration policy.
	EvaluatedAt *time.Time `json:"evaluated_at,omitempty"`
	// The kind of requirement the configuration policy enforces. `notification_profile` checks responders' notification rules.
	PolicyType ConfigurationPolicyPolicyType `json:"policy_type"`
	// The notification requirement. A responder satisfies it with at least one notification rule for `urgency` that uses `channel` and notifies within `max_delay_minutes`.
	Scope ConfigurationPolicyScope `json:"scope"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyAttributes instantiates a new ConfigurationPolicyAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyAttributes(complianceScore float64, enabled bool, enforced bool, policyType ConfigurationPolicyPolicyType, scope ConfigurationPolicyScope) *ConfigurationPolicyAttributes {
	this := ConfigurationPolicyAttributes{}
	this.ComplianceScore = complianceScore
	this.Enabled = enabled
	this.Enforced = enforced
	this.PolicyType = policyType
	this.Scope = scope
	return &this
}

// NewConfigurationPolicyAttributesWithDefaults instantiates a new ConfigurationPolicyAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyAttributesWithDefaults() *ConfigurationPolicyAttributes {
	this := ConfigurationPolicyAttributes{}
	var policyType ConfigurationPolicyPolicyType = CONFIGURATIONPOLICYPOLICYTYPE_NOTIFICATION_PROFILE
	this.PolicyType = policyType
	return &this
}

// GetComplianceScore returns the ComplianceScore field value.
func (o *ConfigurationPolicyAttributes) GetComplianceScore() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.ComplianceScore
}

// GetComplianceScoreOk returns a tuple with the ComplianceScore field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyAttributes) GetComplianceScoreOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ComplianceScore, true
}

// SetComplianceScore sets field value.
func (o *ConfigurationPolicyAttributes) SetComplianceScore(v float64) {
	o.ComplianceScore = v
}

// GetEnabled returns the Enabled field value.
func (o *ConfigurationPolicyAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *ConfigurationPolicyAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetEnforced returns the Enforced field value.
func (o *ConfigurationPolicyAttributes) GetEnforced() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enforced
}

// GetEnforcedOk returns a tuple with the Enforced field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyAttributes) GetEnforcedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enforced, true
}

// SetEnforced sets field value.
func (o *ConfigurationPolicyAttributes) SetEnforced(v bool) {
	o.Enforced = v
}

// GetEvaluatedAt returns the EvaluatedAt field value if set, zero value otherwise.
func (o *ConfigurationPolicyAttributes) GetEvaluatedAt() time.Time {
	if o == nil || o.EvaluatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.EvaluatedAt
}

// GetEvaluatedAtOk returns a tuple with the EvaluatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyAttributes) GetEvaluatedAtOk() (*time.Time, bool) {
	if o == nil || o.EvaluatedAt == nil {
		return nil, false
	}
	return o.EvaluatedAt, true
}

// HasEvaluatedAt returns a boolean if a field has been set.
func (o *ConfigurationPolicyAttributes) HasEvaluatedAt() bool {
	return o != nil && o.EvaluatedAt != nil
}

// SetEvaluatedAt gets a reference to the given time.Time and assigns it to the EvaluatedAt field.
func (o *ConfigurationPolicyAttributes) SetEvaluatedAt(v time.Time) {
	o.EvaluatedAt = &v
}

// GetPolicyType returns the PolicyType field value.
func (o *ConfigurationPolicyAttributes) GetPolicyType() ConfigurationPolicyPolicyType {
	if o == nil {
		var ret ConfigurationPolicyPolicyType
		return ret
	}
	return o.PolicyType
}

// GetPolicyTypeOk returns a tuple with the PolicyType field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyAttributes) GetPolicyTypeOk() (*ConfigurationPolicyPolicyType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PolicyType, true
}

// SetPolicyType sets field value.
func (o *ConfigurationPolicyAttributes) SetPolicyType(v ConfigurationPolicyPolicyType) {
	o.PolicyType = v
}

// GetScope returns the Scope field value.
func (o *ConfigurationPolicyAttributes) GetScope() ConfigurationPolicyScope {
	if o == nil {
		var ret ConfigurationPolicyScope
		return ret
	}
	return o.Scope
}

// GetScopeOk returns a tuple with the Scope field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyAttributes) GetScopeOk() (*ConfigurationPolicyScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Scope, true
}

// SetScope sets field value.
func (o *ConfigurationPolicyAttributes) SetScope(v ConfigurationPolicyScope) {
	o.Scope = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["compliance_score"] = o.ComplianceScore
	toSerialize["enabled"] = o.Enabled
	toSerialize["enforced"] = o.Enforced
	if o.EvaluatedAt != nil {
		if o.EvaluatedAt.Nanosecond() == 0 {
			toSerialize["evaluated_at"] = o.EvaluatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["evaluated_at"] = o.EvaluatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["policy_type"] = o.PolicyType
	toSerialize["scope"] = o.Scope

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ComplianceScore *float64                       `json:"compliance_score"`
		Enabled         *bool                          `json:"enabled"`
		Enforced        *bool                          `json:"enforced"`
		EvaluatedAt     *time.Time                     `json:"evaluated_at,omitempty"`
		PolicyType      *ConfigurationPolicyPolicyType `json:"policy_type"`
		Scope           *ConfigurationPolicyScope      `json:"scope"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ComplianceScore == nil {
		return fmt.Errorf("required field compliance_score missing")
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
		datadog.DeleteKeys(additionalProperties, &[]string{"compliance_score", "enabled", "enforced", "evaluated_at", "policy_type", "scope"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ComplianceScore = *all.ComplianceScore
	o.Enabled = *all.Enabled
	o.Enforced = *all.Enforced
	o.EvaluatedAt = all.EvaluatedAt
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
