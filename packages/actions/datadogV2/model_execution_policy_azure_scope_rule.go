// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ExecutionPolicyAzureScopeRule A rule restricting an Azure scope to specific subscriptions.
type ExecutionPolicyAzureScopeRule struct {
	// The Azure subscription IDs this rule applies to.
	TargetSubscriptions []string `json:"target_subscriptions"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExecutionPolicyAzureScopeRule instantiates a new ExecutionPolicyAzureScopeRule object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExecutionPolicyAzureScopeRule(targetSubscriptions []string) *ExecutionPolicyAzureScopeRule {
	this := ExecutionPolicyAzureScopeRule{}
	this.TargetSubscriptions = targetSubscriptions
	return &this
}

// NewExecutionPolicyAzureScopeRuleWithDefaults instantiates a new ExecutionPolicyAzureScopeRule object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExecutionPolicyAzureScopeRuleWithDefaults() *ExecutionPolicyAzureScopeRule {
	this := ExecutionPolicyAzureScopeRule{}
	return &this
}

// GetTargetSubscriptions returns the TargetSubscriptions field value.
func (o *ExecutionPolicyAzureScopeRule) GetTargetSubscriptions() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.TargetSubscriptions
}

// GetTargetSubscriptionsOk returns a tuple with the TargetSubscriptions field value
// and a boolean to check if the value has been set.
func (o *ExecutionPolicyAzureScopeRule) GetTargetSubscriptionsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetSubscriptions, true
}

// SetTargetSubscriptions sets field value.
func (o *ExecutionPolicyAzureScopeRule) SetTargetSubscriptions(v []string) {
	o.TargetSubscriptions = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExecutionPolicyAzureScopeRule) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["target_subscriptions"] = o.TargetSubscriptions

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExecutionPolicyAzureScopeRule) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TargetSubscriptions *[]string `json:"target_subscriptions"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.TargetSubscriptions == nil {
		return fmt.Errorf("required field target_subscriptions missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"target_subscriptions"})
	} else {
		return err
	}
	o.TargetSubscriptions = *all.TargetSubscriptions

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
