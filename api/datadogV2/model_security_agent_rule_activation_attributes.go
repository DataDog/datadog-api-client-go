// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentRuleActivationAttributes Activation status and compatibility metadata for a Cloud SIEM detection rule.
type SecurityAgentRuleActivationAttributes struct {
	// Whether this detection rule is compatible with Bits Security Analyst.
	Compatible bool `json:"compatible"`
	// Whether Bits Security Analyst investigations are enabled for this detection rule.
	Enabled bool `json:"enabled"`
	// Cloud SIEM rule type (for example, `log_detection` or `signal_correlation`), or an empty string when the rule type is not available.
	RuleType string `json:"rule_type"`
	// Timestamp when the activation state was last modified, or `null` if never explicitly configured.
	UpdatedAt datadog.NullableTime `json:"updated_at,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentRuleActivationAttributes instantiates a new SecurityAgentRuleActivationAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentRuleActivationAttributes(compatible bool, enabled bool, ruleType string) *SecurityAgentRuleActivationAttributes {
	this := SecurityAgentRuleActivationAttributes{}
	this.Compatible = compatible
	this.Enabled = enabled
	this.RuleType = ruleType
	return &this
}

// NewSecurityAgentRuleActivationAttributesWithDefaults instantiates a new SecurityAgentRuleActivationAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentRuleActivationAttributesWithDefaults() *SecurityAgentRuleActivationAttributes {
	this := SecurityAgentRuleActivationAttributes{}
	return &this
}

// GetCompatible returns the Compatible field value.
func (o *SecurityAgentRuleActivationAttributes) GetCompatible() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Compatible
}

// GetCompatibleOk returns a tuple with the Compatible field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentRuleActivationAttributes) GetCompatibleOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Compatible, true
}

// SetCompatible sets field value.
func (o *SecurityAgentRuleActivationAttributes) SetCompatible(v bool) {
	o.Compatible = v
}

// GetEnabled returns the Enabled field value.
func (o *SecurityAgentRuleActivationAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentRuleActivationAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *SecurityAgentRuleActivationAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetRuleType returns the RuleType field value.
func (o *SecurityAgentRuleActivationAttributes) GetRuleType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleType
}

// GetRuleTypeOk returns a tuple with the RuleType field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentRuleActivationAttributes) GetRuleTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleType, true
}

// SetRuleType sets field value.
func (o *SecurityAgentRuleActivationAttributes) SetRuleType(v string) {
	o.RuleType = v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentRuleActivationAttributes) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt.Get()
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentRuleActivationAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.UpdatedAt.Get(), o.UpdatedAt.IsSet()
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *SecurityAgentRuleActivationAttributes) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt.IsSet()
}

// SetUpdatedAt gets a reference to the given datadog.NullableTime and assigns it to the UpdatedAt field.
func (o *SecurityAgentRuleActivationAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt.Set(&v)
}

// SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil.
func (o *SecurityAgentRuleActivationAttributes) SetUpdatedAtNil() {
	o.UpdatedAt.Set(nil)
}

// UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil.
func (o *SecurityAgentRuleActivationAttributes) UnsetUpdatedAt() {
	o.UpdatedAt.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentRuleActivationAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["compatible"] = o.Compatible
	toSerialize["enabled"] = o.Enabled
	toSerialize["rule_type"] = o.RuleType
	if o.UpdatedAt.IsSet() {
		toSerialize["updated_at"] = o.UpdatedAt.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentRuleActivationAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Compatible *bool                `json:"compatible"`
		Enabled    *bool                `json:"enabled"`
		RuleType   *string              `json:"rule_type"`
		UpdatedAt  datadog.NullableTime `json:"updated_at,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Compatible == nil {
		return fmt.Errorf("required field compatible missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.RuleType == nil {
		return fmt.Errorf("required field rule_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"compatible", "enabled", "rule_type", "updated_at"})
	} else {
		return err
	}
	o.Compatible = *all.Compatible
	o.Enabled = *all.Enabled
	o.RuleType = *all.RuleType
	o.UpdatedAt = all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
