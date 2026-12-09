// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentRuleActivationBulkItem A single rule activation entry in a bulk update request.
type SecurityAgentRuleActivationBulkItem struct {
	// Whether to enable Bits Security Analyst investigations for this detection rule.
	Enabled bool `json:"enabled"`
	// The Cloud SIEM detection rule ID.
	RuleId string `json:"rule_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentRuleActivationBulkItem instantiates a new SecurityAgentRuleActivationBulkItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentRuleActivationBulkItem(enabled bool, ruleId string) *SecurityAgentRuleActivationBulkItem {
	this := SecurityAgentRuleActivationBulkItem{}
	this.Enabled = enabled
	this.RuleId = ruleId
	return &this
}

// NewSecurityAgentRuleActivationBulkItemWithDefaults instantiates a new SecurityAgentRuleActivationBulkItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentRuleActivationBulkItemWithDefaults() *SecurityAgentRuleActivationBulkItem {
	this := SecurityAgentRuleActivationBulkItem{}
	return &this
}

// GetEnabled returns the Enabled field value.
func (o *SecurityAgentRuleActivationBulkItem) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentRuleActivationBulkItem) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *SecurityAgentRuleActivationBulkItem) SetEnabled(v bool) {
	o.Enabled = v
}

// GetRuleId returns the RuleId field value.
func (o *SecurityAgentRuleActivationBulkItem) GetRuleId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleId
}

// GetRuleIdOk returns a tuple with the RuleId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentRuleActivationBulkItem) GetRuleIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleId, true
}

// SetRuleId sets field value.
func (o *SecurityAgentRuleActivationBulkItem) SetRuleId(v string) {
	o.RuleId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentRuleActivationBulkItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["enabled"] = o.Enabled
	toSerialize["rule_id"] = o.RuleId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentRuleActivationBulkItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Enabled *bool   `json:"enabled"`
		RuleId  *string `json:"rule_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.RuleId == nil {
		return fmt.Errorf("required field rule_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"enabled", "rule_id"})
	} else {
		return err
	}
	o.Enabled = *all.Enabled
	o.RuleId = *all.RuleId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
