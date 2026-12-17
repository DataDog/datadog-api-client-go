// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHygieneActionBatchRequestAttributes Attributes of the hygiene actions to record.
type SecurityMonitoringRuleHygieneActionBatchRequestAttributes struct {
	// The hygiene actions to record, at most one per rule.
	Actions []SecurityMonitoringRuleHygieneActionBatchItem `json:"actions"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHygieneActionBatchRequestAttributes instantiates a new SecurityMonitoringRuleHygieneActionBatchRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHygieneActionBatchRequestAttributes(actions []SecurityMonitoringRuleHygieneActionBatchItem) *SecurityMonitoringRuleHygieneActionBatchRequestAttributes {
	this := SecurityMonitoringRuleHygieneActionBatchRequestAttributes{}
	this.Actions = actions
	return &this
}

// NewSecurityMonitoringRuleHygieneActionBatchRequestAttributesWithDefaults instantiates a new SecurityMonitoringRuleHygieneActionBatchRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHygieneActionBatchRequestAttributesWithDefaults() *SecurityMonitoringRuleHygieneActionBatchRequestAttributes {
	this := SecurityMonitoringRuleHygieneActionBatchRequestAttributes{}
	return &this
}

// GetActions returns the Actions field value.
func (o *SecurityMonitoringRuleHygieneActionBatchRequestAttributes) GetActions() []SecurityMonitoringRuleHygieneActionBatchItem {
	if o == nil {
		var ret []SecurityMonitoringRuleHygieneActionBatchItem
		return ret
	}
	return o.Actions
}

// GetActionsOk returns a tuple with the Actions field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionBatchRequestAttributes) GetActionsOk() (*[]SecurityMonitoringRuleHygieneActionBatchItem, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Actions, true
}

// SetActions sets field value.
func (o *SecurityMonitoringRuleHygieneActionBatchRequestAttributes) SetActions(v []SecurityMonitoringRuleHygieneActionBatchItem) {
	o.Actions = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHygieneActionBatchRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["actions"] = o.Actions

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHygieneActionBatchRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Actions *[]SecurityMonitoringRuleHygieneActionBatchItem `json:"actions"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Actions == nil {
		return fmt.Errorf("required field actions missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actions"})
	} else {
		return err
	}
	o.Actions = *all.Actions

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
